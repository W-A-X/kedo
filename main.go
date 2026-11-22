package main

import (
	"context"
	"fmt"
	"os"

	"atomgit.com/opcode/kedo/internal/cli"
	"atomgit.com/opcode/kedo/internal/color"
	"atomgit.com/opcode/kedo/internal/download"
	"atomgit.com/opcode/kedo/internal/fileinfo"
)

const version = "1.0.0"

func main() {
	parsed, err := cli.Parse(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, color.Err("kedo: ")+err.Error())
		os.Exit(2)
	}
	if parsed.NoColor {
		color.SetEnabled(false)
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

	exitCode := 0
	for _, u := range parsed.URLs {
		opts := parsed.Opts
		opts.URL = u
		res, err := download.Run(context.Background(), opts)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s %s\n", color.Err("error:"), err.Error())
			if parsed.Opts.ShowError || true {
			}
			exitCode = 1
			continue
		}
		if res != nil && res.Filename != "" && !parsed.Opts.Silent {
			_ = fileinfo.IconFor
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
  --threads <n>              Number of download threads (1-10, default 6)
  --no-color                 Disable colored output
  -h, --help                 Show this help
  -V, --version              Show version

Multi-threaded download is used automatically when the server supports
range requests. Default threads: 6, maximum: 10.
`)
}
