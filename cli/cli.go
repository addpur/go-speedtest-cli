package cli

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"speedtest-web/cli/domain"
	servicepkg "speedtest-web/cli/service"
)

type Options struct {
	domain.CLIOptions
	WebMode     bool
	Help        bool
	Version     bool
	ListServers bool
	Host        string
}

const Version = "speedtest 1.3.0.102 (Go + Playwright Browser Edition)"

func ParseArgs(args []string) Options {
	opts := Options{
		CLIOptions: domain.CLIOptions{
			Precision:        2,
			Format:           "human-readable",
			Unit:             "Mbps",
			Progress:         "yes",
			ProgressInterval: 100,
			CookieFile:       "",
			Verbosity:        0,
			OutputHeader:     false,
			SelectionDetails: false,
		},
		WebMode:     false,
		Help:        false,
		Version:     false,
		ListServers: false,
		Host:        "",
	}

	if envCookie := os.Getenv("SPEEDTEST_COOKIE_FILE"); envCookie != "" {
		opts.CookieFile = envCookie
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		nextVal := func() string {
			if strings.Contains(arg, "=") {
				return strings.SplitN(arg, "=", 2)[1]
			}
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}

		switch {
		case arg == "-h" || arg == "--help":
			opts.Help = true
		case arg == "-V" || arg == "--version":
			opts.Version = true
		case arg == "-L" || arg == "--servers":
			opts.ListServers = true
		case arg == "-s" || strings.HasPrefix(arg, "--server-id"):
			opts.ServerID = nextVal()
		case arg == "-I" || strings.HasPrefix(arg, "--interface"):
		case arg == "-i" || strings.HasPrefix(arg, "--ip"):
		case arg == "-o" || strings.HasPrefix(arg, "--host"):
			opts.Host = nextVal()
		case arg == "-p" || strings.HasPrefix(arg, "--progress"):
			opts.Progress = nextVal()
		case arg == "-P" || strings.HasPrefix(arg, "--precision"):
			if p, err := strconv.Atoi(nextVal()); err == nil && p >= 0 && p <= 8 {
				opts.Precision = p
			}
		case arg == "-f" || strings.HasPrefix(arg, "--format"):
			opts.Format = strings.ToLower(nextVal())
		case strings.HasPrefix(arg, "--progress-update-interval"):
			if ms, err := strconv.Atoi(nextVal()); err == nil {
				opts.ProgressInterval = ms
			}
		case arg == "-u" || strings.HasPrefix(arg, "--unit"):
			opts.Unit = nextVal()
		case arg == "-a":
			opts.Unit = "auto-decimal-bits"
		case arg == "-A":
			opts.Unit = "auto-decimal-bytes"
		case arg == "-b":
			opts.Unit = "auto-binary-bits"
		case arg == "-B":
			opts.Unit = "auto-binary-bytes"
		case arg == "--selection-details":
			opts.SelectionDetails = true
		case arg == "-v" || arg == "-vv" || arg == "-vvv":
			opts.Verbosity += strings.Count(arg, "v")
		case arg == "--output-header":
			opts.OutputHeader = true
		case arg == "--web" || arg == "--server":
			opts.WebMode = true
		}
	}
	return opts
}

func PrintUsage() {
	fmt.Printf(`Speedtest by Ookla is the official command line client for testing the speed and performance of your internet connection.

Version: %s

Usage: speedtest [<options>]
  -h, --help                        Print usage information
  -V, --version                     Print version number
  -L, --servers                     List nearest servers
  -s, --server-id=#                 Specify a server from the server list using its id
  -I, --interface=ARG               Attempt to bind to the specified interface when connecting to servers
  -i, --ip=ARG                      Attempt to bind to the specified IP address when connecting to servers
  -o, --host=ARG                    Specify a server, from the server list, using its host's fully qualified domain name
  -p, --progress=yes|no             Enable or disable progress bar
  -P, --precision=#                 Number of decimals to use (0-8, default=2)
  -f, --format=ARG                  Output format (see below for valid formats)
      --progress-update-interval=#  Progress update interval (100-1000 milliseconds)
  -u, --unit[=ARG]                  Output unit for displaying speeds
  -a                                Shortcut for [-u auto-decimal-bits]
  -A                                Shortcut for [-u auto-decimal-bytes]
  -b                                Shortcut for [-u auto-binary-bits]
  -B                                Shortcut for [-u auto-binary-bytes]
      --selection-details           Show server selection details
      --ca-certificate=ARG          CA Certificate bundle path
  -v                                Logging verbosity
      --output-header               Show output header for CSV and TSV formats

Valid output formats: human-readable (default), csv, tsv, json, jsonl, json-pretty

Valid units for [-u] flag:
   Decimal prefix, bits per second:  bps, kbps, Mbps, Gbps
   Decimal prefix, bytes per second: B/s, kB/s, MB/s, GB/s
   Binary prefix, bits per second:   kibps, Mibps, Gibps
   Binary prefix, bytes per second:  kiB/s, MiB/s, GiB/s
   Auto-scaled prefix: auto-binary-bits, auto-binary-bytes, auto-decimal-bits, auto-decimal-bytes
`, Version)
}

func ListServers() error {
	return servicepkg.NewServerService().ListServers()
}

func ResolveHost(host string) string {
	return servicepkg.NewServerService().ResolveHost(host)
}
