package domain

import "github.com/mxschmitt/playwright-go"

type Playwright interface {
	LaunchChromium(headless bool) (playwright.Browser, error)
	Close() error
}
