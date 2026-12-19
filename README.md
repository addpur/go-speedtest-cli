# go-speedtest-cli

Speedtest CLI replacement built with Go, Fx (Dependency Injection), and Playwright Browser Automation.

Measures internet speed (download, upload, ping, jitter) against Speedtest.net servers. Supports multiple output formats (human-readable, JSON, CSV, TSV) and a REST API service mode.

## Features

- Test download and upload speed against Speedtest.net servers
- Select a specific server with `-s` or `-o` (host)
- List nearest servers with `-L`
- Multiple output formats: human-readable, json, jsonl, json-pretty, csv, tsv
- Configurable units (bps, kbps, Mbps, Gbps, B/s, kB/s, ...)
- Progress indicator during test execution
- Speedtest.net account cookie support to save results to history
- REST API service mode (Fiber) with endpoints `/health`, `/servers`, `/speedtest`
- Clean architecture: domain → service → delivery, DI with `go.uber.org/fx`

## Architecture

```
main.go                      ← Entry point, arg parsing, dispatch
bundlefx/                    ← Fx bundle modules (CoreModules, WebModules, Config)
   bundle.go, config.go, model.go
cli/                         ← CLI feature package (clean architecture)
   cli.go                     ← Options, ParseArgs, PrintUsage, Version
   domain/                    ← Interfaces: CLIService, ServerService, CookieService
   service/                   ← Implementations
   delivery/                  ← CLIHandler.Run()
   module.go                  ← CLIModule fx wiring
speedtest/                   ← Speedtest engine (Playwright)
   domain/                    ← SpeedtestService interface + TestResult model
   service/service.go         ← Run(), FormatResult(), FetchServers()
playwright/                  ← Browser automation wrapper
rest/                        ← REST API delivery (Fiber)
```

## Requirements

- Go 1.27+
- Docker & Docker Compose (for deployment)
- Browser Chromium (handled automatically by playwright-go)

## Installation

### Via Docker Compose (recommended)

```bash
git clone https://github.com/addpur/go-speedtest-cli.git
cd go-speedtest-cli
docker compose build
```

### Via Go

```bash
go run .
```

## Usage

### CLI

```bash
# Show help
go run . --help

# Show version
go run . --version

# List nearest servers
go run . -L

# Run speedtest with a specific server
go run . -s 68900

# Select server via host (-o), auto-resolved to server ID
go run . -o "host-name.speedtest.net"

# Output JSON
go run . -s 68900 -f json

# Output JSON pretty
go run . -s 68900 -f json-pretty

# Output CSV
go run . -s 68900 -f csv

# Output TSV
go run . -s 68900 -f tsv

# Disable progress bar
go run . -s 68900 -p no

# Set decimal precision
go run . -s 68900 -P 4

# REST API service mode
go run . --web
```

### Docker alias (recommended)

Create a `speedtest` command on your system:

```bash
cat << 'EOF' > /usr/local/bin/speedtest
#!/bin/bash

# Check if terminal is attached to Standard Input (file descriptor 0)
if [ -t 0 ]; then
    docker exec -it speedtest-cli speedtest "$@"
else
    docker exec -i speedtest-cli speedtest "$@"
fi
EOF
chmod +x /usr/local/bin/speedtest
```

Usage examples:

```bash
speedtest -H          # Show help
speedtest -L          # List nearest servers
speedtest -s 68900    # Run speedtest with server ID 68900
speedtest -V          # Show version
```

## Speedtest.net Account Cookie

Cookies are used to save test results to your Speedtest.net account history.

### Why cookies?

Without cookies, results will not appear in your Speedtest.net account history.

### How to get cookies

1. Open Chrome/Chromium browser, visit https://www.speedtest.net/
2. Log in to your Speedtest.net account
3. Open DevTools (F12) → **Application** tab → **Cookies** → `https://www.speedtest.net`
4. Copy all cookies (typically `sp_s`, `sp_user_id`, `sp_token`, etc.)
5. Save to `speedtest_cookies.txt` in this format:

```
cookie_name1=cookie_value1; cookie_name2=cookie_value2
```

Example `speedtest_cookies.txt`:

```
sp_s=abc123xyz; sp_user_id=user123; sp_token=tok456
```

6. Run speedtest with env variable or flag:

```bash
SPEEDTEST_COOKIE_FILE=speedtest_cookies.txt go run . -s 68900
```

Or via Docker:

```bash
speedtest -s 68900
```

The file `speedtest_cookies.txt` is mounted to `/data/speedtest_cookies.txt` automatically.

## Example Output

```
Connecting to Speedtest.net...
Test is running (waiting for results)...
.......
Cookie Status: [VALID]

   Speedtest by Ookla

      Server: PT XLSMART Telecom Sejahtera - Jakarta (id: 68900)
         ISP: XL
Idle Latency:    18.00 ms   (jitter: 0.00ms)
    Download:   100.46 Mbps
      Upload:   63.87 Mbps
 Packet Loss:   0.0%
  Result URL: https://www.speedtest.net/result/20046318280

Result saved to history
```

## License

MIT License