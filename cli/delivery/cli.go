package delivery

import (
	"fmt"
	"os"

	"speedtest-web/cli/domain"
)

type CLIHandler struct {
	service domain.CLIService
	cookies domain.CookieService
	opts    domain.CLIOptions
}

func NewCLIHandler(service domain.CLIService, cookies domain.CookieService, opts domain.CLIOptions) *CLIHandler {
	return &CLIHandler{
		service: service,
		cookies: cookies,
		opts:    opts,
	}
}

func (h *CLIHandler) Run() error {
	if h.opts.Format == "human-readable" && h.opts.Progress == "yes" {
		fmt.Fprintln(os.Stderr, "Connecting to Speedtest.net...")
		fmt.Fprintln(os.Stderr, "Test is running (waiting for results)...")
	}

	h.cookies.Validate(h.opts.CookieFile)

	res, err := h.service.Run()
	if err != nil {
		return fmt.Errorf("failed to run speedtest: %w", err)
	}

	if res.CookieValid {
		fmt.Println("Cookie Status: [VALID]")
	} else {
		fmt.Println("Cookie Status: [EXPIRED / INVALID] Please update .speedtest_cookies!")
	}

	out, err := h.service.FormatResult(res)
	if err != nil {
		return fmt.Errorf("failed to format result: %w", err)
	}

	os.Stdout.Write(out)

	if res.CookieValid {
		fmt.Println("Result saved to history")
	}

	return nil
}
