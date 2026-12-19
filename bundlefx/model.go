package bundlefx

import "time"

type Config struct {
	Port       string
	CookieFile string
	Headless   bool
	Timeout    time.Duration
}
