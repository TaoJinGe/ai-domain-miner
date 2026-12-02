package checker

import (
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"strings"
)

// Mock is an explicitly labelled test-only provider. It never claims to
// represent real registry data.
type Mock struct{}

func NewMock() *Mock { return &Mock{} }

func (m *Mock) Mode() string { return "mock" }

func (m *Mock) Test(context.Context) error { return nil }

func (m *Mock) Check(_ context.Context, domain string) Result {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(domain)))
	switch h.Sum32() % 100 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		return Result{Status: StatusAvailable, Registrable: true, Message: "模拟结果：可注册（仅测试）"}
	case 19, 20:
		return Result{Status: StatusPremium, Registrable: true, Message: "模拟结果：溢价可注册（仅测试）"}
	case 21:
		return Result{Status: StatusReserved, Message: "模拟结果：保留域名（仅测试）"}
	default:
		return Result{Status: StatusRegistered, Message: "模拟结果：已注册（仅测试）"}
	}
}

var ErrNotConfigured = errors.New("尚未配置阿里云 AccessKey")

func checkConfig(accessKeyID, secret, endpoint string) error {
	if strings.TrimSpace(accessKeyID) == "" || strings.TrimSpace(secret) == "" {
		return fmt.Errorf("%w：请在设置中填写 AccessKey ID 与 Secret", ErrNotConfigured)
	}
	if strings.TrimSpace(endpoint) == "" {
		return errors.New("阿里云 Endpoint 不能为空")
	}
	return nil
}
