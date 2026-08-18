// Command logtail merges timestamped lines from several log files into one
// stream ordered by time.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/illiam065/logtail-merge/internal/tailer"
)

type options struct {
	follow    bool
	fromStart bool
	interval  time.Duration
	layout    string
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "logtail:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	var opts options
	fs := flag.NewFlagSet("logtail", flag.ContinueOnError)
	fs.SetOutput(out)
	fs.BoolVar(&opts.follow, "follow", false, "keep polling for appended lines")
	fs.BoolVar(&opts.fromStart, "from-start", false, "read existing content instead of tailing from the end")
	fs.DurationVar(&opts.interval, "interval", 250*time.Millisecond, "poll interval used with -follow")
	fs.StringVar(&opts.layout, "ts-layout", "", "extra timestamp layout, Go reference time")
	fs.Usage = func() {
		fmt.Fprintln(out, "usage: logtail [flags] file [file...]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return errors.New("no log files given")
	}
	layouts := tailer.DefaultLayouts
	if opts.layout != "" {
		layouts = append([]string{opts.layout}, layouts...)
	}
	sources := make([]*tailer.Source, 0, fs.NArg())
	for _, path := range fs.Args() {
		source, err := tailer.Open(path, opts.fromStart)
		if err != nil {
			return err
		}
		defer source.Close()
		sources = append(sources, source)
	}
	merger, err := tailer.NewMerger(sources, layouts)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := drain(merger, out); err != nil {
		return err
	}
	if !opts.follow {
		return nil
	}
	ticker := time.NewTicker(opts.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := merger.Refresh(); err != nil {
				return err
			}
			if err := drain(merger, out); err != nil {
				return err
			}
		}
	}
}

// drain prints every line currently buffered across the sources.
func drain(merger *tailer.Merger, out io.Writer) error {
	for {
		line, err := merger.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintln(out, line.Text); err != nil {
			return err
		}
	}
}
