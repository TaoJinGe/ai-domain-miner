package checker

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	domainapi "github.com/alibabacloud-go/domain-20180129/v5/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"

	"aidomainminer/internal/config"
	"aidomainminer/internal/logging"
)

type Aliyun struct {
	client  *domainapi.Client
	timeout time.Duration
}

func NewAliyun(cfg config.AliyunSettings, secret string) (*Aliyun, error) {
	if err := checkConfig(cfg.AccessKeyID, secret, cfg.Endpoint); err != nil {
		return nil, err
	}
	client, err := domainapi.NewClient(&openapi.Config{
		AccessKeyId:     tea.String(strings.TrimSpace(cfg.AccessKeyID)),
		AccessKeySecret: tea.String(strings.TrimSpace(secret)),
		Endpoint:        tea.String(strings.TrimSpace(cfg.Endpoint)),
		RegionId:        tea.String(strings.TrimSpace(cfg.Region)),
		ConnectTimeout:  tea.Int(cfg.TimeoutSec * 1000),
		ReadTimeout:     tea.Int(cfg.TimeoutSec * 1000),
	})
	if err != nil {
		return nil, fmt.Errorf("创建阿里云客户端失败: %w", err)
	}
	return &Aliyun{client: client, timeout: cfg.Timeout()}, nil
}

func (a *Aliyun) Mode() string { return "aliyun" }

func (a *Aliyun) Test(ctx context.Context) error {
	result := a.Check(ctx, "example.com")
	if result.Canceled {
		return ctx.Err()
	}
	if result.Error != "" {
		return errors.New(result.Error)
	}
	return nil
}

func (a *Aliyun) Check(ctx context.Context, domain string) Result {
	var last Result
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			delay := time.Duration(1<<uint(attempt-1)) * 500 * time.Millisecond
			select {
			case <-ctx.Done():
				return Result{Status: StatusFailed, Canceled: true, Error: "查询已取消"}
			case <-time.After(delay):
			}
		}
		last = a.checkOnce(ctx, domain)
		if last.Canceled || last.Error == "" || last.Fatal || !isRetryable(last) {
			return last
		}
	}
	return last
}

func (a *Aliyun) checkOnce(ctx context.Context, domain string) Result {
	if err := ctx.Err(); err != nil {
		return Result{Status: StatusFailed, Canceled: true, Error: "查询已取消"}
	}
	timeoutMS := int(a.timeout.Milliseconds())
	if timeoutMS < 1000 {
		timeoutMS = 15000
	}
	req := &domainapi.CheckDomainRequest{
		DomainName:  tea.String(domain),
		Lang:        tea.String("zh"),
		FeeCommand:  tea.String("create"),
		FeeCurrency: tea.String("CNY"),
		FeePeriod:   tea.Int32(1),
	}
	runtime := &util.RuntimeOptions{
		ReadTimeout:    tea.Int(timeoutMS),
		ConnectTimeout: tea.Int(timeoutMS),
	}
	type outcome struct {
		resp *domainapi.CheckDomainResponse
		err  error
	}
	ch := make(chan outcome, 1)
	go func() {
		defer func() {
			if recover() != nil {
				ch <- outcome{err: errors.New("阿里云 SDK 发生异常")}
			}
		}()
		resp, err := a.client.CheckDomainWithOptions(req, runtime)
		ch <- outcome{resp: resp, err: err}
	}()
	select {
	case <-ctx.Done():
		return Result{Status: StatusFailed, Canceled: true, Error: "查询已取消"}
	case out := <-ch:
		if out.err != nil {
			return classifyAliyunError(out.err)
		}
		return mapAliyunResponse(out.resp)
	}
}

func mapAliyunResponse(resp *domainapi.CheckDomainResponse) Result {
	if resp == nil || resp.Body == nil {
		return Result{Status: StatusUnknown, Message: "阿里云返回空结果"}
	}
	body := resp.Body
	avail := strings.ToLower(strings.TrimSpace(tea.StringValue(body.Avail)))
	reason := strings.TrimSpace(tea.StringValue(body.Reason))
	premium := strings.EqualFold(strings.TrimSpace(tea.StringValue(body.Premium)), "true")
	lowReason := strings.ToLower(reason)
	switch avail {
	case "1", "true", "yes":
		if premium {
			return Result{Status: StatusPremium, Registrable: true, Message: messageOr(reason, "溢价域名，可注册")}
		}
		return Result{Status: StatusAvailable, Registrable: true, Message: messageOr(reason, "可以注册")}
	case "0", "false", "no":
		switch {
		case strings.Contains(lowReason, "reserved") || strings.Contains(reason, "保留"):
			return Result{Status: StatusReserved, Message: messageOr(reason, "保留域名")}
		case strings.Contains(lowReason, "in use"), strings.Contains(lowReason, "registered"),
			strings.Contains(lowReason, "occupied"), strings.Contains(reason, "已被注册"),
			strings.Contains(reason, "已被占用"):
			return Result{Status: StatusRegistered, Message: messageOr(reason, "已被注册")}
		default:
			// Avail=0 is authoritative even when the registrar's Reason text is
			// not one of the strings above: the domain cannot be registered.
			return Result{Status: StatusRegistered, Message: messageOr(reason, "不可注册")}
		}
	case "3":
		return Result{Status: StatusReserved, Message: messageOr(reason, "预登记域名")}
	case "4":
		return Result{Status: StatusReserved, Message: messageOr(reason, "可删除预订域名")}
	case "-2":
		return Result{Status: StatusReserved, Message: messageOr(reason, "暂停注册")}
	case "-3":
		return Result{Status: StatusReserved, Message: messageOr(reason, "黑名单域名")}
	case "-1":
		return Result{Status: StatusFailed, Error: "阿里云返回异常状态: " + messageOr(reason, "Avail=-1")}
	default:
		logging.Warnf("checker unknown Avail=%q Reason=%q Premium=%q Domain=%q",
			avail, reason, tea.StringValue(body.Premium), tea.StringValue(body.DomainName))
		return Result{Status: StatusUnknown, Message: "阿里云返回无法识别的状态"}
	}
}

func classifyAliyunError(err error) Result {
	code, status, msg := sdkErrorFields(err)
	lowCode := strings.ToLower(code)
	lowMsg := strings.ToLower(msg)
	fatal := strings.Contains(lowCode, "invalidaccesskey") || strings.Contains(lowCode, "signature") ||
		strings.Contains(lowCode, "forbidden") || strings.Contains(lowCode, "nopermission") ||
		strings.Contains(lowCode, "unauthorized") || strings.Contains(lowCode, "arrearage") ||
		strings.Contains(lowCode, "balance") || strings.Contains(lowCode, "account") ||
		strings.Contains(lowCode, "riskcontrol") || status == 401 || status == 402 || status == 403
	if strings.Contains(lowMsg, "accesskey") || strings.Contains(lowMsg, "余额") || strings.Contains(lowMsg, "权限") {
		fatal = true
	}
	result := Result{Status: StatusFailed, Error: fmt.Sprintf("阿里云查询失败: %s", messageOr(msg, code))}
	if fatal {
		result.Fatal = true
	}
	if status >= 500 || status == 408 || status == 0 && strings.Contains(lowCode, "network") {
		result.Error = "阿里云网络请求失败，将自动重试: " + messageOr(msg, code)
	}
	if status == 429 || strings.Contains(lowCode, "throttling") || strings.Contains(lowCode, "serviceunavailable") {
		result.Error = "阿里云接口限流或暂时不可用: " + messageOr(msg, code)
	}
	return result
}

func isRetryable(r Result) bool {
	low := strings.ToLower(r.Error)
	return strings.Contains(low, "throttling") || strings.Contains(low, "timeout") ||
		strings.Contains(low, "timed out") || strings.Contains(low, "network") ||
		strings.Contains(low, "connection") || strings.Contains(low, "serviceunavailable") ||
		strings.Contains(low, "限流") || strings.Contains(low, "暂时")
}

func sdkErrorFields(err error) (code string, status int, message string) {
	var sdkErr *tea.SDKError
	if errors.As(err, &sdkErr) {
		code = tea.StringValue(sdkErr.Code)
		message = tea.StringValue(sdkErr.Message)
		if sdkErr.StatusCode != nil {
			status = *sdkErr.StatusCode
		}
		if message == "" {
			message = tea.StringValue(sdkErr.Description)
		}
		return
	}
	message = err.Error()
	low := strings.ToLower(message)
	switch {
	case strings.Contains(low, "timeout"), strings.Contains(low, "deadline"):
		code = "Timeout"
		status = 408
	case strings.Contains(low, "connection"), strings.Contains(low, "network"), strings.Contains(low, "eof"):
		code = "NetworkError"
	}
	return
}

func messageOr(value, fallback string) string {
	if strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}
