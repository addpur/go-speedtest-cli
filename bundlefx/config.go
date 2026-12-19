package bundlefx

import (
	"os"
	"time"

	"go.uber.org/fx"
)

func provideConfig() Config {
	return Config{
		Port:       getEnv("PORT", "3000"),
		CookieFile: getEnv("SPEEDTEST_COOKIE_FILE", "speedtest_cookies.txt"),
		Headless:   true,
		Timeout:    45 * time.Second,
	}
}

func provideCookieFile() string {
	return getEnv("SPEEDTEST_COOKIE_FILE", "speedtest_cookies.txt")
}

func provideHeadless() bool {
	return true
}

func provideTimeout() time.Duration {
	return 45 * time.Second
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

var configModule = fx.Module("config",
	fx.Provide(
		provideConfig,
		provideCookieFile,
		provideHeadless,
		provideTimeout,
	),
)
