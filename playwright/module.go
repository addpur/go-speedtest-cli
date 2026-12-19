package playwright

import (
	"speedtest-web/playwright/service"

	"go.uber.org/fx"
)

var Module = fx.Module("playwright",
	fx.Provide(service.NewPlaywrightManager),
)
