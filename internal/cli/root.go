package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"svg2png/internal/convert"
)

type converter interface {
	Convert(inputPath, outputPath string, opt convert.Options) (convert.Result, error)
}

func NewRootCmd() *cobra.Command {
	return NewRootCmdWithFactory(func() converter {
		return convert.NewService(convert.CommandRunner{})
	})
}

func NewRootCmdWithFactory(factory func() converter) *cobra.Command {
	var (
		inPath     string
		outPath    string
		recursive  bool
		workersRaw string
	)

	cmd := &cobra.Command{
		Use:           "svg2png",
		Short:         "Convert SVG files to PNG using rsvg-convert",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			workers, workersErr := parseWorkers(workersRaw)
			if workersErr != nil {
				return workersErr
			}

			if inInfo, statErr := os.Stat(inPath); statErr == nil && !inInfo.IsDir() && recursive {
				fmt.Fprintln(cmd.ErrOrStderr(), "warning: --recursive/-r is ignored for file input")
			}

			svc := factory()
			reporter := newThrottledProgressReporter(cmd.OutOrStdout(), 200*time.Millisecond)
			result, runErr := svc.Convert(inPath, outPath, convert.Options{
				Recursive: recursive,
				Workers:   workers,
				Progress:  reporter,
			})
			printReport(cmd.OutOrStdout(), cmd.ErrOrStderr(), result, runErr)
			return runErr
		},
	}

	flags := cmd.Flags()
	flags.StringVarP(&inPath, "in", "i", "", "Input SVG file or directory")
	flags.StringVarP(&outPath, "out", "o", "", "Output PNG file or directory root")
	flags.BoolVarP(&recursive, "recursive", "r", false, "Recursively scan subdirectories when input is a directory")
	flags.StringVarP(&workersRaw, "workers", "w", "auto", "Worker count: auto or 1-32")

	_ = cmd.MarkFlagRequired("in")
	_ = cmd.MarkFlagRequired("out")

	return cmd
}

func parseWorkers(raw string) (int, error) {
	if strings.EqualFold(strings.TrimSpace(raw), "auto") {
		workers := runtime.NumCPU()
		if workers < 1 {
			workers = 1
		}
		if workers > convert.MaxWorkers {
			workers = convert.MaxWorkers
		}
		return workers, nil
	}

	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid --workers/-w value %q: use auto or 1-%d", raw, convert.MaxWorkers)
	}
	if err := convert.ValidateWorkersInput(value); err != nil {
		return 0, err
	}
	return value, nil
}

func printReport(stdout io.Writer, stderr io.Writer, result convert.Result, runErr error) {
	if result.Total > 0 || result.Duration > 0 {
		fmt.Fprintf(
			stdout,
			"completed: processed=%d success=%d failed=%d duration=%s\n",
			result.Total,
			result.Success,
			result.Failed,
			result.Duration.Round(time.Millisecond),
		)
	}

	const maxFailureLines = 10
	for i, failure := range result.Failures {
		if i >= maxFailureLines {
			break
		}
		fmt.Fprintf(stderr, "failed: %s -> %s: %v\n", failure.Input, failure.Output, failure.Err)
	}
	if len(result.Failures) > maxFailureLines {
		fmt.Fprintf(stderr, "failed: ... and %d more\n", len(result.Failures)-maxFailureLines)
	}

	if runErr == nil {
		return
	}

	if errors.Is(runErr, convert.ErrPartialFailure) {
		fmt.Fprintf(stderr, "partial failure: %v\n", runErr)
		return
	}

	fmt.Fprintf(stderr, "error: %v\n", runErr)
}

type throttledProgressReporter struct {
	out      io.Writer
	interval time.Duration

	mu           sync.Mutex
	lastPrinted  time.Time
	lastDoneSeen int
}

func newThrottledProgressReporter(out io.Writer, interval time.Duration) *throttledProgressReporter {
	return &throttledProgressReporter{
		out:      out,
		interval: interval,
	}
}

func (r *throttledProgressReporter) OnStart(snapshot convert.ProgressSnapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()

	fmt.Fprintf(
		r.out,
		"starting: mode=%s recursive=%t workers=%d total=%d\n",
		snapshot.Mode,
		snapshot.Recursive,
		snapshot.Workers,
		snapshot.Total,
	)
}

func (r *throttledProgressReporter) OnUpdate(snapshot convert.ProgressSnapshot) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	if snapshot.Done < snapshot.Total && !r.lastPrinted.IsZero() && now.Sub(r.lastPrinted) < r.interval {
		return
	}
	if snapshot.Done == r.lastDoneSeen && snapshot.Done < snapshot.Total {
		return
	}

	r.lastPrinted = now
	r.lastDoneSeen = snapshot.Done

	percent := 0.0
	if snapshot.Total > 0 {
		percent = (float64(snapshot.Done) / float64(snapshot.Total)) * 100
	}

	fmt.Fprintf(
		r.out,
		"progress: %d/%d (%.1f%%) success=%d failed=%d\n",
		snapshot.Done,
		snapshot.Total,
		percent,
		snapshot.Success,
		snapshot.Failed,
	)
}
