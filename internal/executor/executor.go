// Package executor provides concurrent task execution over a set of repositories.
package executor

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/berquerant/git-iter-go/internal/output"
	"github.com/berquerant/git-iter-go/internal/runner"
	"golang.org/x/sync/semaphore"
)

// Task represents a single unit of work: run Command in Dir.
// If Runner is non-nil, it overrides Executor.Runner for this task.
type Task struct {
	Dir     string
	Command []string
	Runner  runner.Runner
}

type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

// Executor runs Tasks concurrently, limited to MaxProcs parallel goroutines.
// All task stdout/stderr are written to Stdout/Stderr respectively.
type Executor struct {
	Runner   runner.Runner
	MaxProcs int
	FailFast bool
	Timeout  time.Duration
	Stdout   io.Writer
	Stderr   io.Writer
}

// Run executes all tasks and waits for them to complete.
// When FailFast is true, the first error cancels the context and halts remaining tasks.
// All errors are collected and returned as a joined error.
func (e *Executor) Run(ctx context.Context, tasks []Task) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	maxProcs := max(e.MaxProcs, 1)
	sem := semaphore.NewWeighted(int64(maxProcs))

	stdout := e.Stdout
	stderr := e.Stderr
	if maxProcs > 1 {
		if stdout != nil {
			stdout = &syncWriter{w: stdout}
		}
		if stderr != nil {
			stderr = &syncWriter{w: stderr}
		}
	}

	var (
		mu   sync.Mutex
		errs []error
		wg   sync.WaitGroup
	)

	for _, task := range tasks {
		if err := sem.Acquire(ctx, 1); err != nil {
			// Context cancelled; stop scheduling new tasks.
			mu.Lock()
			errs = append(errs, err)
			mu.Unlock()
			break
		}
		wg.Go(func() {
			defer sem.Release(1)

			r := e.Runner
			if task.Runner != nil {
				r = task.Runner
			}

			_, taskErr := output.RunLoggedTask(ctx, task.Dir, task.Command, r, e.Timeout, e.FailFast, stdout, stderr)
			if taskErr != nil {
				mu.Lock()
				errs = append(errs, taskErr)
				mu.Unlock()
				if e.FailFast {
					cancel()
				}
			}
		})
	}

	wg.Wait()
	return errors.Join(errs...)
}
