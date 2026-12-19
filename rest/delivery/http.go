package delivery

import (
	"speedtest-web/rest/domain"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"go.uber.org/fx"
)

func provideFiber(svc domain.RestService) *fiber.App {
	app := fiber.New(fiber.Config{})
	app.Use(recover.New())

	app.Get("/health", func(c fiber.Ctx) error {
		return c.SendString(svc.Health())
	})

	app.Get("/servers", func(c fiber.Ctx) error {
		servers, err := svc.ListServers()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(servers)
	})

	app.Get("/speedtest", func(c fiber.Ctx) error {
		serverID := c.Query("server")
		format := c.Query("format", "json")

		out, err := svc.Speedtest(serverID, format)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		if format == "csv" || format == "tsv" {
			if format == "tsv" {
				c.Set("Content-Type", "text/tab-separated-values")
			} else {
				c.Set("Content-Type", "text/csv")
			}
			return c.Send(out)
		}
		c.Set("Content-Type", "application/json")
		return c.Send(out)
	})

	app.Post("/speedtest", func(c fiber.Ctx) error {
		var req struct {
			ServerID string `json:"server_id"`
			Format   string `json:"format"`
		}
		if err := c.Bind().Body(&req); err != nil {
			req.ServerID = c.Query("server")
			req.Format = c.Query("format", "json")
		}
		if req.Format == "" {
			req.Format = "json"
		}

		out, err := svc.Speedtest(req.ServerID, req.Format)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Send(out)
	})

	return app
}

var Module = fx.Module("rest-delivery",
	fx.Provide(provideFiber),
)
