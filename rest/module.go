package rest

import (
	"speedtest-web/rest/delivery"
	"speedtest-web/rest/service"

	"go.uber.org/fx"
)

var Module = fx.Options(
	fx.Provide(service.NewRestService),
	delivery.Module,
)
