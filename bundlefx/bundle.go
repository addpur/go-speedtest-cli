package bundlefx

import (
	"context"

	"speedtest-web/playwright"
	pwdomain "speedtest-web/playwright/domain"
	"speedtest-web/rest"
	"speedtest-web/speedtest"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/fx"
)

var CoreModules = fx.Options(
	configModule,
	playwright.Module,
	fx.Invoke(registerPlaywrightLifecycle),
)

var WebModules = fx.Options(
	speedtest.Module,
	rest.Module,
	fx.Invoke(registerFiberLifecycle),
)

func registerPlaywrightLifecycle(lc fx.Lifecycle, p pwdomain.Playwright) {
	lc.Append(fx.Hook{
		OnStart: func(context.Context) error {
			return nil
		},
		OnStop: func(context.Context) error {
			return p.Close()
		},
	})
}

func registerFiberLifecycle(lc fx.Lifecycle, app *fiber.App, config Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			addr := ":" + config.Port
			go func() {
				if err := app.Listen(addr); err != nil {
					_ = err
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return app.Shutdown()
		},
	})
}
