// Copyright (c) 2026 John Dewey

// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to
// deal in the Software without restriction, including without limitation the
// rights to use, copy, modify, merge, publish, distribute, sublicense, and/or
// sell copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:

// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.

// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
// FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
// DEALINGS IN THE SOFTWARE.

package engine_test

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"
	"github.com/stretchr/testify/suite"

	"github.com/osapi-io/osapi-orchestrator/internal/engine"
)

type RunnerPublicTestSuite struct {
	suite.Suite
}

func TestRunnerPublicTestSuite(t *testing.T) {
	suite.Run(t, new(RunnerPublicTestSuite))
}

func (s *RunnerPublicTestSuite) TestLevelize() {
	noop := func(
		_ context.Context,
		_ *osapi.Client,
	) (*engine.Result, error) {
		return &engine.Result{}, nil
	}

	tests := []struct {
		name         string
		setup        func() []*engine.Task
		validateFunc func([][]*engine.Task)
	}{
		{
			name: "linear chain has 3 levels",
			setup: func() []*engine.Task {
				a := engine.NewTaskFunc("a", noop)
				b := engine.NewTaskFunc("b", noop)
				c := engine.NewTaskFunc("c", noop)
				b.DependsOn(a)
				c.DependsOn(b)

				return []*engine.Task{a, b, c}
			},
			validateFunc: func(levels [][]*engine.Task) {
				s.Len(levels, 3)
			},
		},
		{
			name: "diamond has 3 levels",
			setup: func() []*engine.Task {
				a := engine.NewTaskFunc("a", noop)
				b := engine.NewTaskFunc("b", noop)
				c := engine.NewTaskFunc("c", noop)
				d := engine.NewTaskFunc("d", noop)
				b.DependsOn(a)
				c.DependsOn(a)
				d.DependsOn(b, c)

				return []*engine.Task{a, b, c, d}
			},
			validateFunc: func(levels [][]*engine.Task) {
				s.Len(levels, 3)
			},
		},
		{
			name: "independent tasks in 1 level",
			setup: func() []*engine.Task {
				a := engine.NewTaskFunc("a", noop)
				b := engine.NewTaskFunc("b", noop)

				return []*engine.Task{a, b}
			},
			validateFunc: func(levels [][]*engine.Task) {
				s.Len(levels, 1)
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			tt.validateFunc(engine.ExportLevelize(tt.setup()))
		})
	}
}

// okChanged is a task that succeeds and reports a change.
func okChanged(
	_ context.Context,
	_ *osapi.Client,
) (*engine.Result, error) {
	return &engine.Result{Changed: true}, nil
}

// okUnchanged is a task that succeeds and reports no change.
func okUnchanged(
	_ context.Context,
	_ *osapi.Client,
) (*engine.Result, error) {
	return &engine.Result{}, nil
}

// failAfter is a task that fails with "boom" after d.
func failAfter(
	d time.Duration,
) engine.TaskFn {
	return func(
		_ context.Context,
		_ *osapi.Client,
	) (*engine.Result, error) {
		time.Sleep(d)

		return nil, fmt.Errorf("boom")
	}
}

// retryPlan builds a plan with a retry count of 2 and one task "op" that
// counts its runs in calls and returns err, or no result when noResult is
// set. configure marks the task before the run.
func retryPlan(
	calls *atomic.Int32,
	err error,
	noResult bool,
	configure func(task *engine.Task),
) (*engine.Plan, *engine.Task) {
	plan := engine.NewPlan(nil, engine.WithRetry(engine.Retry(2)))
	task := plan.TaskFunc("op", func(
		_ context.Context,
		_ *osapi.Client,
	) (*engine.Result, error) {
		calls.Add(1)
		if noResult {
			return nil, nil
		}

		return nil, err
	})
	configure(task)

	return plan, task
}

func (s *RunnerPublicTestSuite) TestRun() {
	// A row that keeps state between its setup and its validateFunc is built
	// by a function that declares the state, so that each row has its own.
	type runRow struct {
		name         string
		setup        func(cancel context.CancelFunc) *engine.Plan
		validateFunc func(runner *engine.ExportRunner, report *engine.Report, err error)
	}

	retryRow := func(
		name string,
		taskErr error,
		noResult bool,
		configure func(task *engine.Task),
		validate func(err error, calls int32, task *engine.Task),
	) runRow {
		var calls atomic.Int32
		var task *engine.Task

		return runRow{
			name: name,
			setup: func(_ context.CancelFunc) *engine.Plan {
				var plan *engine.Plan
				plan, task = retryPlan(&calls, taskErr, noResult, configure)

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, _ *engine.Report, err error) {
				validate(err, calls.Load(), task)
			},
		}
	}
	safe := func(_ *engine.Task) {}

	tests := []runRow{
		{
			name: "OnlyIfChanged skip stores StatusSkipped",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))

				dep := plan.TaskFunc("dep", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					return &engine.Result{Changed: false}, nil
				})

				child := plan.TaskFunc("child", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					return &engine.Result{Changed: true}, nil
				})
				child.DependsOn(dep)
				child.OnlyIfChanged()

				return plan
			},
			validateFunc: func(runner *engine.ExportRunner, _ *engine.Report, _ error) {
				result := runner.GetResult("child")
				s.Require().NotNil(result)
				s.Equal(engine.StatusSkipped, result.Status)
			},
		},
		{
			name: "failed task stores StatusFailed",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))

				plan.TaskFunc("failing", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					return nil, fmt.Errorf("deliberate error")
				})

				return plan
			},
			validateFunc: func(runner *engine.ExportRunner, _ *engine.Report, _ error) {
				result := runner.GetResult("failing")
				s.Require().NotNil(result)
				s.Equal(engine.StatusFailed, result.Status)
			},
		},
		{
			name: "guard-false skip stores StatusSkipped",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))

				plan.TaskFunc("guarded", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					return &engine.Result{Changed: true}, nil
				}).When(func(_ engine.Results) bool {
					return false
				})

				return plan
			},
			validateFunc: func(runner *engine.ExportRunner, _ *engine.Report, _ error) {
				result := runner.GetResult("guarded")
				s.Require().NotNil(result)
				s.Equal(engine.StatusSkipped, result.Status)
			},
		},
		{
			name: "dependency-failed skip stores StatusSkipped",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))

				dep := plan.TaskFunc("dep", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					return nil, fmt.Errorf("deliberate error")
				})

				child := plan.TaskFunc("child", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					return &engine.Result{Changed: true}, nil
				})
				child.DependsOn(dep)

				return plan
			},
			validateFunc: func(runner *engine.ExportRunner, _ *engine.Report, _ error) {
				result := runner.GetResult("child")
				s.Require().NotNil(result)
				s.Equal(engine.StatusSkipped, result.Status)
			},
		},
		{
			name: "successful changed task stores StatusChanged",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))
				plan.TaskFunc("ok", okChanged)

				return plan
			},
			validateFunc: func(runner *engine.ExportRunner, _ *engine.Report, _ error) {
				result := runner.GetResult("ok")
				s.Require().NotNil(result)
				s.Equal(engine.StatusChanged, result.Status)
			},
		},
		{
			name: "successful unchanged task stores StatusUnchanged",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))
				plan.TaskFunc("ok", okUnchanged)

				return plan
			},
			validateFunc: func(runner *engine.ExportRunner, _ *engine.Report, _ error) {
				result := runner.GetResult("ok")
				s.Require().NotNil(result)
				s.Equal(engine.StatusUnchanged, result.Status)
			},
		},
		func() runRow {
			var guardCalled atomic.Bool

			return runRow{
				name: "guard can see guard-skipped task status",
				setup: func(_ context.CancelFunc) *engine.Plan {
					plan := engine.NewPlan(nil, engine.OnError(engine.Continue))

					guarded := plan.TaskFunc("guarded", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						return &engine.Result{Changed: true}, nil
					})
					guarded.When(func(_ engine.Results) bool {
						return false
					})

					observer := plan.TaskFunc("observer", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						return &engine.Result{Changed: false}, nil
					})
					observer.DependsOn(guarded)
					observer.When(func(r engine.Results) bool {
						guardCalled.Store(true)
						res := r.Get("guarded")

						return res != nil && res.Status == engine.StatusSkipped
					})

					return plan
				},
				validateFunc: func(runner *engine.ExportRunner, _ *engine.Report, _ error) {
					s.True(guardCalled.Load())
					result := runner.GetResult("observer")
					s.Require().NotNil(result)
					s.Equal(engine.StatusUnchanged, result.Status)
				},
			}
		}(),
		func() runRow {
			var captured atomic.Value

			return runRow{
				name: "receives upstream result data",
				setup: func(_ context.CancelFunc) *engine.Plan {
					plan := engine.NewPlan(nil, engine.OnError(engine.StopAll))

					a := plan.TaskFunc("a", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						return &engine.Result{
							Changed: true,
							Data:    map[string]any{"hostname": "web-01"},
						}, nil
					})

					b := plan.TaskFuncWithResults("b", func(
						_ context.Context,
						_ *osapi.Client,
						results engine.Results,
					) (*engine.Result, error) {
						r := results.Get("a")
						if r != nil {
							if h, ok := r.Data["hostname"].(string); ok {
								captured.Store(h)
							}
						}

						return &engine.Result{Changed: false}, nil
					})
					b.DependsOn(a)

					return plan
				},
				validateFunc: func(_ *engine.ExportRunner, _ *engine.Report, err error) {
					s.Require().NoError(err)
					s.Equal("web-01", captured.Load())
				},
			}
		}(),
		{
			name: "success result includes data",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.StopAll))

				plan.TaskFunc("a", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					return &engine.Result{
						Changed: true,
						Data:    map[string]any{"stdout": "hello"},
					}, nil
				})

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.Require().NoError(err)

				var found bool
				for _, tr := range report.Tasks {
					if tr.Name == "a" {
						found = true

						s.Equal("hello", tr.Data["stdout"])
					}
				}

				s.True(found)
			},
		},
		{
			name: "TaskFunc error preserves Changed and HostResults",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))

				plan.TaskFunc("failing", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					return &engine.Result{
						Changed: true,
						HostResults: []engine.HostResult{
							{Hostname: "web-01", Changed: true},
							{Hostname: "web-02", Error: "timeout"},
						},
					}, fmt.Errorf("partial failure")
				})

				return plan
			},
			validateFunc: func(runner *engine.ExportRunner, _ *engine.Report, _ error) {
				result := runner.GetResult("failing")
				s.Require().NotNil(result)
				s.Equal(engine.StatusFailed, result.Status)
				s.True(result.Changed)
				s.Len(result.HostResults, 2)
			},
		},
		{
			name: "same-level tasks read the results while siblings write them",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))
				dep := plan.TaskFunc("dep", okChanged)

				for i := range 8 {
					plan.TaskFuncWithResults(
						fmt.Sprintf("reader-%d", i),
						func(
							_ context.Context,
							_ *osapi.Client,
							results engine.Results,
						) (*engine.Result, error) {
							for range 50 {
								for name := range results {
									_ = results.Get(name)
								}
							}

							return &engine.Result{}, nil
						},
					).DependsOn(dep)
					plan.TaskFunc(fmt.Sprintf("writer-%d", i), okChanged).DependsOn(dep)
				}

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.NoError(err)
				s.Len(report.Tasks, 17)
			},
		},
		func() runRow {
			var calls atomic.Int32

			return runRow{
				name: "a cancelled context stops the plan before the next level",
				setup: func(cancel context.CancelFunc) *engine.Plan {
					plan := engine.NewPlan(nil, engine.OnError(engine.Continue))
					a := plan.TaskFunc("a", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						cancel()

						return &engine.Result{}, nil
					})
					plan.TaskFunc("b", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						calls.Add(1)

						return &engine.Result{}, nil
					}).DependsOn(a)

					return plan
				},
				validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
					s.ErrorIs(err, context.Canceled)
					s.Equal(int32(0), calls.Load())
					s.Require().Len(report.Tasks, 2)
					s.Equal(engine.StatusSkipped, report.Tasks[1].Status)
					s.Equal("plan stopped", report.Tasks[1].Reason)
				},
			}
		}(),
		func() runRow {
			var calls atomic.Int32

			return runRow{
				name: "an already cancelled context runs no task",
				setup: func(cancel context.CancelFunc) *engine.Plan {
					cancel()

					plan := engine.NewPlan(nil, engine.OnError(engine.Continue))
					plan.TaskFunc("never", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						calls.Add(1)

						return &engine.Result{}, nil
					})

					return plan
				},
				validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
					s.ErrorIs(err, context.Canceled)
					s.Equal(int32(0), calls.Load())
					s.Equal(engine.StatusSkipped, report.Tasks[0].Status)
					s.Equal("plan stopped", report.Tasks[0].Reason)
				},
			}
		}(),
		{
			name: "StopAll stops the tasks beside the failed one, which are skipped",
			setup: func(_ context.CancelFunc) *engine.Plan {
				started := make(chan struct{})
				plan := engine.NewPlan(nil, engine.OnError(engine.StopAll))
				plan.TaskFunc("fails", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					// Fail only once the sibling runs, so the cancel stops
					// it in its wait.
					<-started

					return nil, fmt.Errorf("boom")
				})
				plan.TaskFunc("waits", func(
					ctx context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					close(started)

					select {
					case <-ctx.Done():
						return nil, ctx.Err()
					case <-time.After(5 * time.Second):
						return &engine.Result{}, nil
					}
				})

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				// The sibling stops at once in its wait. Only the failure
				// is in the error; the sibling is skipped, not failed.
				s.EqualError(err, `step "fails": boom`)
				s.Require().Len(report.Tasks, 2)
				s.Equal(engine.StatusFailed, report.Tasks[0].Status)
				s.Equal(engine.StatusSkipped, report.Tasks[1].Status)
				s.Equal("plan stopped", report.Tasks[1].Reason)
				s.NoError(report.Tasks[1].Error)
				s.Less(report.Duration, 4*time.Second)
			},
		},
		{
			name: "a nil result with no error fails the task",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.StopAll))
				plan.TaskFunc("nil", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					return nil, nil
				})

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.EqualError(err, `step "nil": task "nil" returned no result`)
				s.Equal(engine.StatusFailed, report.Tasks[0].Status)
			},
		},
		func() runRow {
			var calls atomic.Int32

			return runRow{
				name: "a negative retry count runs the task once",
				setup: func(_ context.CancelFunc) *engine.Plan {
					plan := engine.NewPlan(nil, engine.WithRetry(engine.Retry(-1)))
					plan.TaskFunc("once", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						calls.Add(1)

						return &engine.Result{}, nil
					})

					return plan
				},
				validateFunc: func(_ *engine.ExportRunner, _ *engine.Report, err error) {
					s.NoError(err)
					s.Equal(int32(1), calls.Load())
				},
			}
		}(),
		{
			name: "a panic in a task fails the task",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))
				plan.TaskFunc("panics", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					panic("bad input")
				})

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.ErrorContains(err, `task "panics" panicked: bad input`)
				s.Equal(engine.StatusFailed, report.Tasks[0].Status)
				s.ErrorContains(report.Tasks[0].Error, `task "panics" panicked: bad input`)
				s.ErrorContains(report.Tasks[0].Error, "goroutine")
			},
		},
		{
			name: "a panic in a guard fails the task and frees the lock",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.OnError(engine.Continue))
				plan.TaskFunc("guarded", okChanged).When(func(_ engine.Results) bool {
					panic("bad guard")
				})
				plan.TaskFunc("beside", okChanged)

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.Error(err)
				s.Len(report.Tasks, 2)
				s.Equal(engine.StatusFailed, report.Tasks[0].Status)
				s.Equal(engine.StatusChanged, report.Tasks[1].Status)
			},
		},
		func() runRow {
			var calls atomic.Int32

			return runRow{
				name: "a retry stops when the context is cancelled",
				setup: func(cancel context.CancelFunc) *engine.Plan {
					plan := engine.NewPlan(nil, engine.WithRetry(engine.Retry(5)))
					plan.TaskFunc("cancels", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						calls.Add(1)
						cancel()

						return nil, fmt.Errorf("boom")
					})

					return plan
				},
				validateFunc: func(_ *engine.ExportRunner, _ *engine.Report, err error) {
					s.Error(err)
					s.Equal(int32(1), calls.Load())
				},
			}
		}(),
		func() runRow {
			var calls atomic.Int32

			return runRow{
				name: "a step retries and then continues the plan",
				setup: func(_ context.CancelFunc) *engine.Plan {
					plan := engine.NewPlan(nil)
					flaky := plan.TaskFunc("flaky", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						calls.Add(1)

						return nil, fmt.Errorf("boom")
					})
					flaky.Retry(engine.Retry(2))
					flaky.OnError(engine.Continue)

					independent := plan.TaskFunc("first", okChanged)
					plan.TaskFunc("later", okChanged).DependsOn(independent)

					return plan
				},
				validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
					s.Error(err)
					s.Equal(int32(3), calls.Load())
					statuses := statusMap(report)
					s.Equal(engine.StatusFailed, statuses["flaky"])
					s.Equal(engine.StatusChanged, statuses["later"])
				},
			}
		}(),
		{
			name: "the error joins each failure of the level, with its step",
			setup: func(_ context.CancelFunc) *engine.Plan {
				// Both tasks start before either fails, so that neither
				// sees the cancel of the other.
				var started sync.WaitGroup
				started.Add(2)

				fails := func(msg string) engine.TaskFn {
					return func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						started.Done()
						started.Wait()

						return nil, fmt.Errorf("%s", msg)
					}
				}

				plan := engine.NewPlan(nil)
				plan.TaskFunc("a", fails("boom a"))
				plan.TaskFunc("b", fails("boom b"))

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, _ *engine.Report, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), `step "a": boom a`)
				s.Contains(err.Error(), `step "b": boom b`)
			},
		},
		func() runRow {
			var calls atomic.Int32

			return runRow{
				name: "the steps after a stop are in the report as skipped",
				setup: func(_ context.CancelFunc) *engine.Plan {
					plan := engine.NewPlan(nil)
					fails := plan.TaskFunc("fails", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						return nil, fmt.Errorf("boom")
					})
					next := plan.TaskFunc("next", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						calls.Add(1)

						return &engine.Result{}, nil
					})
					next.DependsOn(fails)
					plan.TaskFunc("last", okChanged).DependsOn(next)

					return plan
				},
				validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
					s.EqualError(err, `step "fails": boom`)
					s.Equal(int32(0), calls.Load())
					s.Require().Len(report.Tasks, 3)

					for _, tr := range report.Tasks[1:] {
						s.Equal(engine.StatusSkipped, tr.Status)
						s.Equal("plan stopped", tr.Reason)
					}
				},
			}
		}(),
		func() runRow {
			var calls atomic.Int32

			return runRow{
				name: "a plan-level retry applies to a task with no retry of its own",
				setup: func(_ context.CancelFunc) *engine.Plan {
					plan := engine.NewPlan(
						nil,
						engine.OnError(engine.Continue),
						engine.WithRetry(engine.Retry(1)),
					)
					plan.TaskFunc("flaky", func(
						_ context.Context,
						_ *osapi.Client,
					) (*engine.Result, error) {
						calls.Add(1)

						return nil, fmt.Errorf("boom")
					})

					return plan
				},
				validateFunc: func(_ *engine.ExportRunner, _ *engine.Report, err error) {
					s.Error(err)
					s.Equal(int32(2), calls.Load())
				},
			}
		}(),
		retryRow(
			"a 500 is retried",
			&osapi.ServerError{APIError: osapi.APIError{StatusCode: 500}},
			false,
			safe,
			func(err error, calls int32, task *engine.Task) {
				s.Error(err)
				s.Equal(int32(3), calls)
				s.False(task.Unsafe())
			},
		),
		retryRow(
			"a 429 is retried",
			&osapi.APIError{StatusCode: 429, Message: "api"},
			false,
			safe,
			func(err error, calls int32, task *engine.Task) {
				s.Error(err)
				s.Equal(int32(3), calls)
				s.False(task.Unsafe())
			},
		),
		retryRow(
			"a lost connection is retried",
			fmt.Errorf("dial tcp: connection refused"),
			false,
			safe,
			func(err error, calls int32, task *engine.Task) {
				s.Error(err)
				s.Equal(int32(3), calls)
				s.False(task.Unsafe())
			},
		),
		retryRow(
			"a 400 is not retried",
			&osapi.ValidationError{APIError: osapi.APIError{StatusCode: 400}},
			false,
			safe,
			func(err error, calls int32, task *engine.Task) {
				s.Error(err)
				s.Equal(int32(1), calls)
				s.False(task.Unsafe())
			},
		),
		retryRow(
			"a wrapped 404 is not retried",
			fmt.Errorf("get: %w", &osapi.NotFoundError{
				APIError: osapi.APIError{StatusCode: 404},
			}),
			false,
			safe,
			func(err error, calls int32, task *engine.Task) {
				s.Error(err)
				s.Equal(int32(1), calls)
				s.False(task.Unsafe())
			},
		),
		retryRow(
			"a permanent error is not retried",
			engine.Permanent(fmt.Errorf("bad input")),
			false,
			safe,
			func(err error, calls int32, task *engine.Task) {
				s.Error(err)
				s.Equal(int32(1), calls)
				s.False(task.Unsafe())
			},
		),
		retryRow(
			"a task with no result is not retried",
			nil,
			true,
			safe,
			func(err error, calls int32, task *engine.Task) {
				s.Error(err)
				s.Equal(int32(1), calls)
				s.False(task.Unsafe())
			},
		),
		retryRow(
			"an unsafe task is not retried",
			&osapi.APIError{StatusCode: 503, Message: "api"},
			false,
			func(task *engine.Task) {
				task.SetUnsafe()
			},
			func(err error, calls int32, task *engine.Task) {
				s.Error(err)
				s.Equal(int32(1), calls)
				s.True(task.Unsafe())
			},
		),
		retryRow(
			"an unsafe task that allows it is retried",
			&osapi.APIError{StatusCode: 503, Message: "api"},
			false,
			func(task *engine.Task) {
				task.SetUnsafe()
				task.SetRetryUnsafe()
			},
			func(err error, calls int32, task *engine.Task) {
				s.Error(err)
				s.Equal(int32(3), calls)
				s.True(task.Unsafe())
			},
		),
		{
			name: "a failed Continue task makes Run return its error",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil)
				plan.TaskFunc("a", failAfter(0)).OnError(engine.Continue)
				plan.TaskFunc("b", okUnchanged)

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.ErrorContains(err, `step "a": boom`)
				s.Equal(engine.StatusFailed, statusMap(report)["a"])
				s.Equal(engine.StatusUnchanged, statusMap(report)["b"])
			},
		},
		{
			name: "a task that the plan never reached has its own short duration",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil)
				a := plan.TaskFunc("a", failAfter(200*time.Millisecond))
				plan.TaskFunc("b", okUnchanged).DependsOn(a)

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.Error(err)

				for _, tr := range report.Tasks {
					if tr.Name == "b" {
						s.Equal(engine.StatusSkipped, tr.Status)
						s.Less(tr.Duration, 100*time.Millisecond)
					}
				}
			},
		},
		{
			name: "a sibling that wraps the cancel with %v is stopped, not failed",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil)
				plan.TaskFunc("fail", failAfter(50*time.Millisecond))
				plan.TaskFunc("sib", func(
					ctx context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					<-ctx.Done()

					return nil, fmt.Errorf("call: %v", ctx.Err())
				})

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.ErrorContains(err, `step "fail": boom`)
				s.NotContains(err.Error(), `step "sib"`)

				for _, tr := range report.Tasks {
					if tr.Name == "sib" {
						s.Equal(engine.StatusSkipped, tr.Status)
						s.Equal("plan stopped", tr.Reason)
					}
				}
			},
		},
		{
			name: "a sibling that fails on its own after the cancel stays failed",
			setup: func(_ context.CancelFunc) *engine.Plan {
				// The sibling must start before the cancel: a task that
				// the plan stopped before it started is skipped, not run.
				started := make(chan struct{})
				plan := engine.NewPlan(nil)
				plan.TaskFunc("fail", func(
					_ context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					<-started

					return nil, fmt.Errorf("boom")
				})
				plan.TaskFunc("sib", func(
					ctx context.Context,
					_ *osapi.Client,
				) (*engine.Result, error) {
					close(started)
					<-ctx.Done()

					return nil, fmt.Errorf("boom")
				})

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.ErrorContains(err, `step "sib": boom`)
				s.Equal(engine.StatusFailed, statusMap(report)["sib"])
			},
		},
		{
			name: "a panic in a plan or level hook does not stop the run",
			setup: func(_ context.CancelFunc) *engine.Plan {
				boom := func() { panic("hook") }
				plan := engine.NewPlan(nil, engine.WithHooks(engine.Hooks{
					BeforePlan:  func(engine.PlanSummary) { boom() },
					BeforeLevel: func(int, []*engine.Task, bool) { boom() },
					AfterLevel:  func(int, []engine.TaskResult) { boom() },
					AfterPlan:   func(*engine.Report) { boom() },
				}))
				plan.TaskFunc("a", okUnchanged)

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.NoError(err)
				s.Equal(engine.StatusUnchanged, statusMap(report)["a"])
			},
		},
		{
			name: "a panic in the skip hook of a task the plan never reached is dropped",
			setup: func(_ context.CancelFunc) *engine.Plan {
				plan := engine.NewPlan(nil, engine.WithHooks(engine.Hooks{
					OnSkip: func(*engine.Task, string) { panic("hook") },
				}))
				a := plan.TaskFunc("a", failAfter(0))
				plan.TaskFunc("b", okUnchanged).DependsOn(a)

				return plan
			},
			validateFunc: func(_ *engine.ExportRunner, report *engine.Report, err error) {
				s.ErrorContains(err, `step "a": boom`)
				s.Equal(engine.StatusSkipped, statusMap(report)["b"])
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			runner := engine.ExportNewRunner(tt.setup(cancel))
			report, err := runner.Run(ctx)

			s.Require().NotNil(report)
			tt.validateFunc(runner, report, err)
		})
	}
}
