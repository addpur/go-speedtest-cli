package cli

import (
	"context"
	"fmt"
	"os"

	"speedtest-web/cli/delivery"
	"speedtest-web/cli/domain"
	"speedtest-web/cli/service"
	"speedtest-web/speedtest"

	"go.uber.org/fx"
)

func CLIModule(opts Options) fx.Option {
	cliOptions := opts.CLIOptions
	if cliOptions.CookieFile == "" {
		cliOptions.CookieFile = "speedtest_cookies.txt"
	}

	return fx.Options(
		speedtest.Module,
		fx.Provide(
			func() domain.CLIOptions { return cliOptions },
			service.NewCLIService,
			service.NewCookieService,
			delivery.NewCLIHandler,
		),
		fx.Invoke(func(lc fx.Lifecycle, cliHandler *delivery.CLIHandler, shutdowner fx.Shutdowner) {
			lc.Append(fx.Hook{
				OnStart: func(ctx context.Context) error {
					go func() {
						if err := cliHandler.Run(); err != nil {
							fmt.Fprintln(os.Stderr, err)
						}
						_ = shutdowner.Shutdown()
					}()
					return nil
				},
			})
		}),
	)
}
