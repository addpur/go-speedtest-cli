package domain

import stdomain "speedtest-web/speedtest/domain"

type CLIService interface {
	Run() (*stdomain.TestResult, error)
	FormatResult(res *stdomain.TestResult) ([]byte, error)
}

type ServerService interface {
	ListServers() error
	ResolveHost(host string) string
}

type CookieService interface {
	Validate(cookieFile string)
}
