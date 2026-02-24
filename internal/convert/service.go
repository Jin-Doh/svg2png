package convert

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"svg2png/internal/fs"
)

var ErrPartialFailure = errors.New("one or more conversions failed")

type Failure struct {
	Input  string
	Output string
	Err    error
}

type Result struct {
	Total    int
	Success  int
	Failed   int
	Failures []Failure
	Duration time.Duration
}

type Service struct {
	runner Runner
}

func NewService(runner Runner) *Service {
	return &Service{runner: runner}
}

func (s *Service) Convert(inputPath, outputPath string, opt Options) (Result, error) {
	if inputPath == "" || outputPath == "" {
		return Result{}, errors.New("both -in and -out are required")
	}

	opt = normalizeOptions(opt)
	startedAt := time.Now()

	info, err := os.Stat(inputPath)
	if err != nil {
		return Result{}, fmt.Errorf("failed to stat input path: %w", err)
	}

	if info.IsDir() {
		return s.convertDirectory(inputPath, outputPath, opt, startedAt)
	}
	return s.convertFile(inputPath, outputPath, opt, startedAt)
}

func (s *Service) convertFile(inputFile, outputFile string, opt Options, startedAt time.Time) (Result, error) {
	snapshot := ProgressSnapshot{
		Mode:      modeName(false),
		Recursive: false,
		Workers:   1,
		Total:     1,
		Done:      0,
		Success:   0,
		Failed:    0,
		StartedAt: startedAt,
	}
	opt.Progress.OnStart(snapshot)

	if !fs.IsSVGFile(inputFile) {
		return Result{}, fmt.Errorf("input file is not .svg: %s", inputFile)
	}
	if err := os.MkdirAll(filepath.Dir(outputFile), 0o755); err != nil {
		return Result{}, fmt.Errorf("failed to create output directory: %w", err)
	}

	err := s.runConvert(inputFile, outputFile)
	if err != nil {
		result := Result{
			Total:  1,
			Failed: 1,
			Failures: []Failure{
				{Input: inputFile, Output: outputFile, Err: err},
			},
			Duration: time.Since(startedAt),
		}
		snapshot.Done = 1
		snapshot.Failed = 1
		opt.Progress.OnUpdate(snapshot)
		return result, err
	}

	result := Result{
		Total:    1,
		Success:  1,
		Duration: time.Since(startedAt),
	}
	snapshot.Done = 1
	snapshot.Success = 1
	opt.Progress.OnUpdate(snapshot)
	return result, nil
}

func (s *Service) convertDirectory(inputRoot, outputRoot string, opt Options, startedAt time.Time) (Result, error) {
	if err := os.MkdirAll(outputRoot, 0o755); err != nil {
		return Result{}, fmt.Errorf("failed to create output root: %w", err)
	}

	svgFiles, err := fs.DiscoverSVGFiles(inputRoot, opt.Recursive)
	if err != nil {
		return Result{}, fmt.Errorf("failed to discover svg files: %w", err)
	}
	if len(svgFiles) == 0 {
		if opt.Recursive {
			return Result{}, fmt.Errorf("no .svg files found under %s", inputRoot)
		}
		return Result{}, fmt.Errorf("no .svg files found in %s (use --recursive/-r to include subdirectories)", inputRoot)
	}

	result := Result{
		Total: len(svgFiles),
	}
	tasks := make([]conversionTask, 0, len(svgFiles))

	for _, in := range svgFiles {
		out, mapErr := fs.MapOutputPath(inputRoot, in, outputRoot)
		if mapErr != nil {
			result.Failed++
			result.Failures = append(result.Failures, Failure{Input: in, Err: mapErr})
			continue
		}
		tasks = append(tasks, conversionTask{
			input:  in,
			output: out,
		})
	}

	workers := opt.Workers
	if len(tasks) > 0 && workers > len(tasks) {
		workers = len(tasks)
	}
	if workers < 1 {
		workers = 1
	}

	snapshot := ProgressSnapshot{
		Mode:      modeName(true),
		Recursive: opt.Recursive,
		Workers:   workers,
		Total:     result.Total,
		Done:      result.Failed,
		Success:   result.Success,
		Failed:    result.Failed,
		StartedAt: startedAt,
	}
	opt.Progress.OnStart(snapshot)
	if result.Failed > 0 {
		opt.Progress.OnUpdate(snapshot)
	}

	if len(tasks) > 0 {
		s.runTasks(tasks, workers, &result, snapshot, opt.Progress)
	}

	sort.Slice(result.Failures, func(i, j int) bool {
		if result.Failures[i].Input == result.Failures[j].Input {
			return result.Failures[i].Output < result.Failures[j].Output
		}
		return result.Failures[i].Input < result.Failures[j].Input
	})
	result.Duration = time.Since(startedAt)

	if result.Failed > 0 {
		return result, fmt.Errorf("%w: %d/%d failed", ErrPartialFailure, result.Failed, result.Total)
	}
	return result, nil
}

type conversionTask struct {
	input  string
	output string
}

type taskResult struct {
	input  string
	output string
	err    error
}

func (s *Service) runTasks(
	tasks []conversionTask,
	workers int,
	result *Result,
	baseSnapshot ProgressSnapshot,
	reporter ProgressReporter,
) {
	jobs := make(chan conversionTask)
	results := make(chan taskResult, len(tasks))

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range jobs {
				if err := os.MkdirAll(filepath.Dir(task.output), 0o755); err != nil {
					results <- taskResult{input: task.input, output: task.output, err: err}
					continue
				}
				runErr := s.runConvert(task.input, task.output)
				results <- taskResult{input: task.input, output: task.output, err: runErr}
			}
		}()
	}

	go func() {
		for _, task := range tasks {
			jobs <- task
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	for item := range results {
		if item.err != nil {
			result.Failed++
			result.Failures = append(result.Failures, Failure{
				Input:  item.input,
				Output: item.output,
				Err:    item.err,
			})
		} else {
			result.Success++
		}

		snapshot := baseSnapshot
		snapshot.Success = result.Success
		snapshot.Failed = result.Failed
		snapshot.Done = result.Success + result.Failed
		reporter.OnUpdate(snapshot)
	}
}

func (s *Service) runConvert(inputFile, outputFile string) error {
	err := s.runner.Run("rsvg-convert", "-o", outputFile, inputFile)
	if err == nil {
		return nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("rsvg-convert is not installed or not in PATH: %w", err)
	}
	return fmt.Errorf("conversion failed for %s -> %s: %w", inputFile, outputFile, err)
}
