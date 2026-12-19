package main

import (
	"fmt"
	"os"
	"time"

	"speedtest-web/bundlefx"
	"speedtest-web/cli"
	"speedtest-web/common"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

func main() {
	opts := cli.ParseArgs(os.Args[1:])

	if opts.Help {
		cli.PrintUsage()
		return
	}
	if opts.Version {
		fmt.Println(cli.Version)
		return
	}
	if opts.ListServers {
		if err := cli.ListServers(); err != nil {
			fmt.Fprintf(os.Stderr, "Error fetching servers: %v\n", err)
			os.Exit(1)
		}
		return
	}

	if opts.Host != "" && opts.ServerID == "" {
		opts.ServerID = cli.ResolveHost(opts.Host)
	}

	var mode fx.Option
	if opts.WebMode {
		mode = bundlefx.WebModules
	} else {
		mode = cli.CLIModule(opts)
	}

	app := fx.New(
		bundlefx.CoreModules,
		mode,
		fx.StopTimeout(common.StopTimeoutBundleFx*time.Second),
		fx.WithLogger(func() fxevent.Logger { return fxevent.NopLogger }),
	)
	app.Run()
}
