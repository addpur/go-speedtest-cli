package service

import (
	"fmt"
	"os"
	"strings"

	"speedtest-web/cli/domain"
	stdomain "speedtest-web/speedtest/domain"
	speedtestpkg "speedtest-web/speedtest/service"
)

type cliService struct {
	svc  stdomain.SpeedtestService
	opts domain.CLIOptions
}

func NewCLIService(svc stdomain.SpeedtestService, opts domain.CLIOptions) domain.CLIService {
	return &cliService{svc: svc, opts: opts}
}

func (s *cliService) Run() (*stdomain.TestResult, error) {
	return s.svc.Run(s.opts.ServerID)
}

func (s *cliService) FormatResult(res *stdomain.TestResult) ([]byte, error) {
	return s.svc.FormatResult(res, s.opts.Format, s.opts.Precision, s.opts.Unit, s.opts.OutputHeader)
}

type serverService struct{}

func NewServerService() domain.ServerService {
	return &serverService{}
}

func (s *serverService) ListServers() error {
	servers, err := speedtestpkg.FetchServers()
	if err != nil {
		return fmt.Errorf("failed to fetch servers: %w", err)
	}
	fmt.Println("Closest servers:")
	fmt.Println()
	fmt.Printf("    ID  Name                           Location             Country\n")
	fmt.Printf("==============================================================================\n")
	for _, srv := range servers {
		fmt.Printf("%6s  %-30s %-20s %s\n", srv.ID, srv.Sponsor, srv.Name, srv.Country)
	}
	return nil
}

func (s *serverService) ResolveHost(host string) string {
	servers, err := speedtestpkg.FetchServers()
	if err != nil {
		return ""
	}
	for _, srv := range servers {
		if matchHost(srv.Host, host) {
			return srv.ID
		}
	}
	return ""
}

type cookieService struct{}

func NewCookieService() domain.CookieService {
	return &cookieService{}
}

func (s *cookieService) Validate(cookieFile string) {
	if cookieFile == "" {
		return
	}
	if _, err := os.Stat(cookieFile); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Cookie file %s not found/empty. Running as guest.\n", cookieFile)
	}
}

func matchHost(serverHost, host string) bool {
	return serverHost == host ||
		strings.EqualFold(serverHost, host) ||
		strings.Contains(strings.ToLower(serverHost), strings.ToLower(host))
}
