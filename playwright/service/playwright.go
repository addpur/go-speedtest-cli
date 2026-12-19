package service

import (
	"speedtest-web/playwright/domain"

	"github.com/mxschmitt/playwright-go"
)

type PlaywrightManager struct {
	pw *playwright.Playwright
}

func NewPlaywrightManager() (domain.Playwright, error) {
	pw, err := playwright.Run()
	if err != nil {
		return nil, err
	}
	return &PlaywrightManager{pw: pw}, nil
}

func (m *PlaywrightManager) LaunchChromium(headless bool) (playwright.Browser, error) {
	return m.pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(headless),
		Args: []string{
			"--no-sandbox",
			"--disable-setuid-sandbox",
			"--disable-dev-shm-usage",
			"--disable-blink-features=AutomationControlled",
		},
	})
}

func (m *PlaywrightManager) Close() error {
	m.pw.Stop()
	return nil
}
