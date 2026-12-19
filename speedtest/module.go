package speedtest

import (
	"speedtest-web/speedtest/service"

	"go.uber.org/fx"
)

var Module = fx.Module("speedtest",
	fx.Provide(service.NewSpeedtestService),
)
