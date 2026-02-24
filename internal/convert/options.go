package convert

import (
	"fmt"
	"time"
)

const MaxWorkers = 32

type Options struct {
	Recursive bool
	Workers   int
	Progress  ProgressReporter
}

type ProgressSnapshot struct {
	Mode      string
	Recursive bool
	Workers   int
	Total     int
	Done      int
	Success   int
	Failed    int
	StartedAt time.Time
}

type ProgressReporter interface {
	OnStart(snapshot ProgressSnapshot)
	OnUpdate(snapshot ProgressSnapshot)
}

type noopProgressReporter struct{}

func (noopProgressReporter) OnStart(snapshot ProgressSnapshot) {}

func (noopProgressReporter) OnUpdate(snapshot ProgressSnapshot) {}

func normalizeOptions(opt Options) Options {
	if opt.Workers < 1 {
		opt.Workers = 1
	}
	if opt.Workers > MaxWorkers {
		opt.Workers = MaxWorkers
	}
	if opt.Progress == nil {
		opt.Progress = noopProgressReporter{}
	}
	return opt
}

func modeName(isDir bool) string {
	if isDir {
		return "directory"
	}
	return "file"
}

func ValidateWorkersInput(value int) error {
	if value < 1 || value > MaxWorkers {
		return fmt.Errorf("workers must be between 1 and %d", MaxWorkers)
	}
	return nil
}
