package domain

import "github.com/mxschmitt/playwright-go"

type SpeedtestService interface {
	ResolveHost(host string) string
	LoadCookies(cookieFile string) ([]playwright.OptionalCookie, bool)
	Run(serverID string) (*TestResult, error)
	FormatResult(res *TestResult, format string, precision int, unit string, outputHeader bool) ([]byte, error)
}
