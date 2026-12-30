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

package orchestrator_test

import (
	"context"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"
	"github.com/stretchr/testify/suite"

	"github.com/osapi-io/osapi-orchestrator/pkg/orchestrator"
)

type RetryPublicTestSuite struct {
	suite.Suite
}

func TestRetryPublicTestSuite(t *testing.T) {
	suite.Run(t, new(RetryPublicTestSuite))
}

func (s *RetryPublicTestSuite) TestRetry() {
	tests := []struct {
		name   string
		status int
		build  func(o *orchestrator.Orchestrator)
		// validateFunc gets the error of Run and the time of each call
		// to the controller.
		validateFunc func(err error, times []time.Time)
	}{
		{
			name:   "a command that fails with a 503 does not run again",
			status: http.StatusServiceUnavailable,
			build: func(o *orchestrator.Orchestrator) {
				o.CommandExec("_any", osapi.CommandExecInput{Command: "uptime"}).Retry(2)
			},
			validateFunc: func(err error, times []time.Time) {
				s.Error(err)
				s.Len(times, 1)
			},
		},
		{
			name:   "a command that allows it runs again",
			status: http.StatusServiceUnavailable,
			build: func(o *orchestrator.Orchestrator) {
				o.CommandExec("_any", osapi.CommandExecInput{Command: "uptime"}).
					Retry(2).
					RetryUnsafe()
			},
			validateFunc: func(err error, times []time.Time) {
				s.Error(err)
				s.Len(times, 3)
			},
		},
		{
			name:   "a reboot that fails does not run again",
			status: http.StatusServiceUnavailable,
			build: func(o *orchestrator.Orchestrator) {
				o.PowerReboot("_any", osapi.PowerRebootInput{}).Retry(2)
			},
			validateFunc: func(err error, times []time.Time) {
				s.Error(err)
				s.Len(times, 1)
			},
		},
		{
			name:   "an unsafe host step of an extension that fails does not run again",
			status: http.StatusServiceUnavailable,
			build: func(o *orchestrator.Orchestrator) {
				call := backups{c: o.Client()}.Create
				orchestrator.HostStep(o, "create-backup", orchestrator.UnsafeWrite, "_any", backupInput{}, call).
					Retry(2)
			},
			validateFunc: func(err error, times []time.Time) {
				s.Error(err)
				s.Len(times, 1)
			},
		},
		{
			name:   "a host step of an extension that writes runs again",
			status: http.StatusServiceUnavailable,
			build: func(o *orchestrator.Orchestrator) {
				call := backups{c: o.Client()}.Create
				orchestrator.HostStep(o, "create-backup", orchestrator.Write, "_any", backupInput{}, call).
					Retry(2)
			},
			validateFunc: func(err error, times []time.Time) {
				s.Error(err)
				s.Len(times, 3)
			},
		},
		{
			name:   "a read that fails with a 503 runs again",
			status: http.StatusServiceUnavailable,
			build: func(o *orchestrator.Orchestrator) {
				o.HostnameGet("_any").Retry(2)
			},
			validateFunc: func(err error, times []time.Time) {
				s.Error(err)
				s.Len(times, 3)
			},
		},
		{
			name:   "a read that fails with a 400 does not run again",
			status: http.StatusBadRequest,
			build: func(o *orchestrator.Orchestrator) {
				o.HostnameGet("_any").Retry(2)
			},
			validateFunc: func(err error, times []time.Time) {
				s.Error(err)
				s.Len(times, 1)
			},
		},
		{
			name:   "Retry waits 1s, then 2s, with no backoff set",
			status: http.StatusTooManyRequests,
			build:  func(o *orchestrator.Orchestrator) { o.HostnameGet("_any").Retry(2) },
			validateFunc: func(err error, times []time.Time) {
				s.Error(err)
				s.Require().Len(times, 3)
				// The jitter keeps at least half of each delay.
				first, second := times[1].Sub(times[0]), times[2].Sub(times[1])
				s.GreaterOrEqual(first, 500*time.Millisecond)
				s.LessOrEqual(first, time.Second)
				s.GreaterOrEqual(second, time.Second)
				s.LessOrEqual(second, 2*time.Second)
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			// The clock of the bubble is fake, so the backoff takes no time.
			synctest.Test(s.T(), func(*testing.T) {
				var times []time.Time

				o := orchestrator.New("http://controller.example.com", "token",
					orchestrator.WithClientOptions(osapi.WithHTTPTransport(
						roundTripFunc(func(r *http.Request) (*http.Response, error) {
							times = append(times, time.Now())

							return answer(r, tt.status, `{"error":"no"}`), nil
						}),
					)),
				)
				tt.build(o)

				_, err := o.Run(context.Background())
				tt.validateFunc(err, times)
			})
		})
	}
}

func (s *RetryPublicTestSuite) TestRetryable() {
	tests := []struct {
		name         string
		err          error
		validateFunc func(got bool)
	}{
		{
			name: "an error with no type can be retried",
			err:  errors.New("reset"),
			validateFunc: func(got bool) {
				s.True(got)
			},
		},
		{
			name: "a permanent error cannot be retried",
			err:  orchestrator.Permanent(errors.New("bad")),
			validateFunc: func(got bool) {
				s.False(got)
			},
		},
		{
			name: "a cancelled context cannot be retried",
			err:  context.Canceled,
			validateFunc: func(got bool) {
				s.False(got)
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			tt.validateFunc(orchestrator.Retryable(tt.err))
		})
	}
}

func (s *RetryPublicTestSuite) TestPlanOptions() {
	fails := func(
		_ context.Context,
		_ *osapi.Client,
		_ orchestrator.Results,
	) (*orchestrator.Result, error) {
		return nil, errors.New("boom")
	}

	tests := []struct {
		name         string
		opts         []orchestrator.Option
		build        func(o *orchestrator.Orchestrator, runs *atomic.Int32)
		validateFunc func(report *orchestrator.Report, err error, runs int32)
	}{
		{
			name: "WithOnError(Continue) lets the independent steps run",
			opts: []orchestrator.Option{orchestrator.WithOnError(orchestrator.Continue)},
			build: func(o *orchestrator.Orchestrator, runs *atomic.Int32) {
				o.TaskFunc("fail", fails)
				o.TaskFunc("other", func(
					_ context.Context,
					_ *osapi.Client,
					_ orchestrator.Results,
				) (*orchestrator.Result, error) {
					runs.Add(1)

					return &orchestrator.Result{}, nil
				})
			},
			validateFunc: func(report *orchestrator.Report, _ error, runs int32) {
				s.Require().NotNil(report)
				s.Equal(int32(1), runs)

				for _, tr := range report.Tasks {
					if tr.Name == "fail" {
						s.Equal(orchestrator.TaskStatusFailed, tr.Status)
					}
				}
			},
		},
		{
			name: "WithRetry retries a step that sets no retry of its own",
			opts: []orchestrator.Option{orchestrator.WithRetry(2)},
			build: func(o *orchestrator.Orchestrator, runs *atomic.Int32) {
				o.TaskFunc("flaky", func(
					_ context.Context,
					_ *osapi.Client,
					_ orchestrator.Results,
				) (*orchestrator.Result, error) {
					if runs.Add(1) < 3 {
						return nil, errors.New("not yet")
					}

					return &orchestrator.Result{Changed: true}, nil
				})
			},
			validateFunc: func(_ *orchestrator.Report, err error, runs int32) {
				s.NoError(err)
				s.Equal(int32(3), runs)
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			synctest.Test(s.T(), func(*testing.T) {
				var runs atomic.Int32

				o := orchestrator.New("http://127.0.0.1:0", "token", tt.opts...)
				tt.build(o, &runs)

				report, err := o.Run(context.Background())
				tt.validateFunc(report, err, runs.Load())
			})
		})
	}
}
