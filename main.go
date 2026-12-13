package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"atomgit.com/opcode/kedo/internal/cli"
	"atomgit.com/opcode/kedo/internal/color"
	"atomgit.com/opcode/kedo/internal/download"
)

const version = "1.1.0"

func main() {
	parsed, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, color.Err("kedo: ")+err.Error())
		os.Exit(2)
	}
	if parsed.NoColor {
		color.SetEnabled(false)
	}

	// Optional JSON config (~/.kedorc.json): only fills unset defaults.
	if cfg, cerr := cli.LoadConfig(""); cerr == nil {
		if parsed.Opts.Threads == 0 && cfg.Jobs > 0 {
			parsed.Opts.Threads = cfg.Jobs
		}
		if parsed.Opts.UserAgent == "" && cfg.UserAgent != "" {
			parsed.Opts.UserAgent = cfg.UserAgent
		}
		if parsed.Opts.Proxy == "" && cfg.Proxy != "" {
			parsed.Opts.Proxy = cfg.Proxy
		}
		if cfg.NoColor {
			color.SetEnabled(false)
		}
	}
	if parsed.Help {
		printHelp()
		return
	}
	if parsed.Version {
		fmt.Printf("kedo %s (curl-compatible, multi-threaded downloader)\n", version)
		return
	}
	if len(parsed.URLs) == 0 {
		printHelp()
		os.Exit(2)
	}

	// multiple URLs without explicit output -> remote name per file
	if len(parsed.URLs) > 1 && parsed.Opts.Output == "" {
		parsed.Opts.RemoteName = true
	}

	// Ctrl+C (SIGINT/SIGTERM) cancels the download; partial bytes stay
	// on disk and can be resumed with -C -.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	exitCode := 0
	for _, u := range parsed.URLs {
		opts := parsed.Opts
		opts.URL = u
		_, err := download.Run(ctx, opts)
		if err == nil {
			fmt.Fprintln(os.Stderr, color.BlueStr("Powered by kedo"))
		}
		if err != nil {
			if ctx.Err() != nil {
				fmt.Fprintln(os.Stderr, color.Err("kedo: ")+context.Cause(ctx).Error())
				os.Exit(130)
			}
			fmt.Fprintf(os.Stderr, "%s %s\n", color.Err("error:"), err.Error())
			exitCode = 1
			continue
		}
	}
	os.Exit(exitCode)
}

func printHelp() {
	fmt.Print(`Usage: kedo [options] <url> [url...]

kedo is a curl-compatible, multi-threaded downloader.

Options (curl-compatible subset):
  -o, --output <file>       Write to file instead of stdout
  -O, --remote-name         Write output to a file named as the remote file
  -J, --remote-header-name  Use the header-provided filename
  -L, --location            Follow redirects
  -X, --request <method>    Specify request method
  -H, --header <header>     Pass custom header
  -u, --user <user:pass>    Server user and password
  -d, --data <data>         HTTP POST data
  -s, --silent              Silent mode
  -S, --show-error          Show error even in silent mode
  -v, --verbose             Verbose
  -k, --insecure            Allow insecure SSL
  -C, --continue-at <off>   Resume from offset ('-' for auto)
  -r, --range <range>       Range request
  -A, --user-agent <name>   User agent
  -e, --referer <URL>       Referer
  -x, --proxy <proxy>       Proxy
  -m, --max-time <secs>     Max time
  -I, --head                Show headers only
  -i, --include             Include headers in output
  -D, --dump-header <file>  Dump headers to file
  -f, --fail                Fail on HTTP errors
  -J                         (see above)
  --compressed               Request compressed response
  --retry <num>              Retry count
  --retry-delay <secs>       Retry delay
  --connect-timeout <secs>   Connect timeout
  --jobs <n>                 Number of download jobs/threads (1-10, default 6)
  --no-color                 Disable colored output
  -h, --help                 Show this help
  -V, --version              Show version

Multi-threaded download is used automatically when the server supports
range requests. Default threads: 6, maximum: 10.

Environment:
  KEDO_JOBS / KEDO_THREADS   Default download jobs when --jobs is not given
  NO_COLOR / FORCE_COLOR     Disable / force colored output

FTP: ftp:// URLs download in passive mode (EPSV with PASV fallback).
Login is anonymous by default; use -u user:password or URL userinfo.
Multi-threaded FTP uses REST resumption when the server supports it.
`)
}
