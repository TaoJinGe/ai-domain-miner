package app

import "errors"

const (
	aliyunAccessKeyURL      = "https://ram.console.aliyun.com/manage/ak"
	aliyunCheckDomainDocURL = "https://help.aliyun.com/zh/dws/developer-reference/api-domain-2018-01-29-checkdomain"
)

func (s *Service) OpenAliyunAPI() error {
	return s.openExternalURL(aliyunAccessKeyURL)
}

func (s *Service) OpenAliyunAPIDocs() error {
	return s.openExternalURL(aliyunCheckDomainDocURL)
}

func (s *Service) openExternalURL(url string) error {
	c := s.controller
	c.mu.Lock()
	app := c.app
	c.mu.Unlock()
	if app == nil {
		return errors.New("窗口尚未就绪")
	}
	return app.Browser.OpenURL(url)
}
