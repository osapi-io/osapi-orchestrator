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
	"testing"
	"time"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"
	"github.com/stretchr/testify/suite"

	"github.com/osapi-io/osapi-orchestrator/pkg/orchestrator"
)

type ResultPublicTestSuite struct {
	suite.Suite
}

func (s *ResultPublicTestSuite) TestDecode() {
	var broadcast osapi.CommandResult

	tests := []struct {
		name         string
		results      map[string]*orchestrator.Result
		lookupName   string
		target       any
		validateFunc func(error)
	}{
		{
			name: "Decodes hostname from host results",
			results: map[string]*orchestrator.Result{
				"get-hostname": {
					Changed: false,
					Data:    map[string]any{"results": []any{}},
					HostResults: []orchestrator.HostResult{
						{
							Hostname: "web-01",
							Data: map[string]any{
								"hostname": "web-01",
								"name":     "web-01.example.com",
							},
						},
					},
				},
			},
			lookupName: "get-hostname",
			target:     &osapi.HostnameEntry{},
			validateFunc: func(decodeErr error) {
				s.NoError(decodeErr)
				r := orchestrator.NewResults(map[string]*orchestrator.Result{
					"get-hostname": {
						Data: map[string]any{"results": []any{}},
						HostResults: []orchestrator.HostResult{
							{
								Hostname: "web-01",
								Data: map[string]any{
									"hostname": "web-01",
									"name":     "web-01.example.com",
								},
							},
						},
					},
				})
				var h osapi.HostnameEntry
				err := r.Decode("get-hostname", &h)
				s.Require().NoError(err)
				s.Equal("web-01", h.Hostname)
				s.Equal("web-01.example.com", h.Name)
			},
		},
		{
			name: "Decodes command from host results",
			results: map[string]*orchestrator.Result{
				"run-uptime": {
					Data: map[string]any{"results": []any{}},
					HostResults: []orchestrator.HostResult{
						{
							Hostname: "web-01",
							Data: map[string]any{
								"stdout":      "12:34:56 up 10 days",
								"exit_code":   float64(0),
								"duration_ms": float64(42),
							},
						},
					},
				},
			},
			lookupName: "run-uptime",
			target:     &osapi.CommandResult{},
			validateFunc: func(decodeErr error) {
				s.NoError(decodeErr)
				r := orchestrator.NewResults(map[string]*orchestrator.Result{
					"run-uptime": {
						Data: map[string]any{"results": []any{}},
						HostResults: []orchestrator.HostResult{
							{
								Hostname: "web-01",
								Data: map[string]any{
									"stdout":      "12:34:56 up 10 days",
									"exit_code":   float64(0),
									"duration_ms": float64(42),
								},
							},
						},
					},
				})
				var cmd osapi.CommandResult
				err := r.Decode("run-uptime", &cmd)
				s.Require().NoError(err)
				s.Equal("12:34:56 up 10 days", cmd.Stdout)
				s.Equal(0, cmd.ExitCode)
				s.Equal(int64(42), cmd.DurationMS)
			},
		},
		{
			name: "Falls back to Data when no host results",
			results: map[string]*orchestrator.Result{
				"summarize": {
					Changed: true,
					Data:    map[string]any{"host": "web-01"},
				},
			},
			lookupName: "summarize",
			target:     &map[string]any{},
			validateFunc: func(decodeErr error) {
				s.NoError(decodeErr)
				r := orchestrator.NewResults(map[string]*orchestrator.Result{
					"summarize": {
						Changed: true,
						Data:    map[string]any{"host": "web-01"},
					},
				})
				var m map[string]any
				err := r.Decode("summarize", &m)
				s.Require().NoError(err)
				s.Equal("web-01", m["host"])
			},
		},
		{
			name: "Returns error for a step with no data, as Report.Decode does",
			results: map[string]*orchestrator.Result{
				"empty-task": {Data: nil},
			},
			lookupName: "empty-task",
			target:     &osapi.HostnameEntry{},
			validateFunc: func(decodeErr error) {
				s.EqualError(decodeErr, `no result data for "empty-task"`)
			},
		},
		{
			name:       "Returns error for missing result",
			results:    map[string]*orchestrator.Result{},
			lookupName: "nonexistent",
			target:     &osapi.HostnameEntry{},
			validateFunc: func(err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "no result for")
			},
		},
		{
			name: "Decodes command error from host results",
			results: map[string]*orchestrator.Result{
				"run-cmd": {
					Changed: true,
					Data:    map[string]any{"results": []any{}},
					HostResults: []orchestrator.HostResult{
						{
							Hostname: "web-01",
							Error:    "exec failed",
							Data: map[string]any{
								"stdout":      "partial output",
								"stderr":      "command not found",
								"exit_code":   float64(127),
								"duration_ms": float64(50),
								"error":       "exec failed",
							},
						},
					},
				},
			},
			lookupName: "run-cmd",
			target:     &osapi.CommandResult{},
			validateFunc: func(decodeErr error) {
				s.NoError(decodeErr)
				r := orchestrator.NewResults(map[string]*orchestrator.Result{
					"run-cmd": {
						Changed: true,
						Data:    map[string]any{"results": []any{}},
						HostResults: []orchestrator.HostResult{
							{
								Hostname: "web-01",
								Error:    "exec failed",
								Data: map[string]any{
									"stdout":      "partial output",
									"stderr":      "command not found",
									"exit_code":   float64(127),
									"duration_ms": float64(50),
									"error":       "exec failed",
								},
							},
						},
					},
				})
				var cmd osapi.CommandResult
				err := r.Decode("run-cmd", &cmd)
				s.Require().NoError(err)
				s.Equal("exec failed", cmd.Error)
				s.Equal(127, cmd.ExitCode)
				s.Equal("command not found", cmd.Stderr)
			},
		},
		{
			name: "Returns error when unmarshal fails",
			results: map[string]*orchestrator.Result{
				"bad-task": {
					Data: map[string]any{"hostname": 12345},
				},
			},
			lookupName: "bad-task",
			target:     &struct{ Hostname chan int }{},
			validateFunc: func(err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "decode result data")
			},
		},
		{
			name: "Returns error when marshal fails",
			results: map[string]*orchestrator.Result{
				"bad-marshal": {
					Data: map[string]any{"fn": func() {}},
				},
			},
			lookupName: "bad-marshal",
			target:     &osapi.HostnameEntry{},
			validateFunc: func(err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "marshal result data")
			},
		},
		{
			name: "a result with two hosts is refused, and no host stands in for the others",
			results: map[string]*orchestrator.Result{
				"run-uptime": {
					HostResults: []orchestrator.HostResult{
						{Hostname: "web-01", Data: map[string]any{"stdout": "one"}},
						{Hostname: "web-02", Data: map[string]any{"stdout": "two"}},
					},
				},
			},
			lookupName: "run-uptime",
			target:     &broadcast,
			validateFunc: func(err error) {
				s.ErrorContains(err, `"run-uptime" has 2 host results: read them with HostResults`)
				s.Empty(broadcast.Stdout)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			results := orchestrator.NewResults(tc.results)

			tc.validateFunc(results.Decode(tc.lookupName, tc.target))
		})
	}
}

func (s *ResultPublicTestSuite) TestReportHostResults() {
	report := &orchestrator.Report{
		Tasks: []orchestrator.TaskResult{
			{Name: "health-check"},
			{
				Name: "list-interface",
				HostResults: []orchestrator.HostResult{
					{Hostname: "web-01", Status: "ok", Data: map[string]any{"name": "eth0"}},
					{Hostname: "web-01", Status: "ok", Data: map[string]any{"name": "lo"}},
				},
			},
		},
	}

	tests := []struct {
		name         string
		task         string
		validateFunc func(got []orchestrator.HostResult)
	}{
		{
			name: "a task with items has one host result for each item",
			task: "list-interface",
			validateFunc: func(got []orchestrator.HostResult) {
				s.Require().Len(got, 2)
				for i, want := range []string{"eth0", "lo"} {
					var entry osapi.InterfaceEntry
					s.Require().NoError(got[i].Decode(&entry))
					s.Equal(want, entry.Name)
					s.Equal("web-01", got[i].Hostname)
				}
			},
		},
		{
			name: "a task with no host results returns nil",
			task: "health-check",
			validateFunc: func(got []orchestrator.HostResult) {
				s.Nil(got)
			},
		},
		{
			name: "an unknown task returns nil",
			task: "missing",
			validateFunc: func(got []orchestrator.HostResult) {
				s.Nil(got)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			tc.validateFunc(report.HostResults(tc.task))
		})
	}
}

func (s *ResultPublicTestSuite) TestStructToMap() {
	tests := []struct {
		name         string
		v            any
		validateFunc func(map[string]any, error)
	}{
		{
			name: "Uses the JSON tags of the struct",
			v:    osapi.HostnameEntry{Hostname: "web-01"},
			validateFunc: func(m map[string]any, err error) {
				s.Require().NoError(err)
				s.Equal("web-01", m["hostname"])
			},
		},
		{
			name: "Returns the error of a value that is not a JSON object",
			v:    "web-01",
			validateFunc: func(m map[string]any, err error) {
				s.ErrorContains(err, "decode string:")
				s.Nil(m)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			tc.validateFunc(orchestrator.StructToMap(tc.v))
		})
	}
}

func (s *ResultPublicTestSuite) TestReportSummary() {
	tests := []struct {
		name         string
		tasks        []orchestrator.TaskResult
		validateFunc func(string)
	}{
		{
			name:  "Empty report",
			tasks: nil,
			validateFunc: func(summary string) {
				s.Equal("0 tasks", summary)
			},
		},
		{
			name: "All changed",
			tasks: []orchestrator.TaskResult{
				{Name: "a", Status: orchestrator.TaskStatusChanged},
				{Name: "b", Status: orchestrator.TaskStatusChanged},
			},
			validateFunc: func(summary string) {
				s.Equal("2 tasks, 2 changed", summary)
			},
		},
		{
			name: "All unchanged",
			tasks: []orchestrator.TaskResult{
				{Name: "a", Status: orchestrator.TaskStatusUnchanged},
			},
			validateFunc: func(summary string) {
				s.Equal("1 tasks, 1 unchanged", summary)
			},
		},
		{
			name: "Mixed statuses",
			tasks: []orchestrator.TaskResult{
				{Name: "a", Status: orchestrator.TaskStatusChanged},
				{Name: "b", Status: orchestrator.TaskStatusUnchanged},
				{Name: "c", Status: orchestrator.TaskStatusSkipped},
				{Name: "d", Status: orchestrator.TaskStatusFailed},
			},
			validateFunc: func(summary string) {
				s.Equal("4 tasks, 1 changed, 1 unchanged, 1 skipped, 1 failed", summary)
			},
		},
		{
			name: "Skipped only",
			tasks: []orchestrator.TaskResult{
				{Name: "a", Status: orchestrator.TaskStatusSkipped},
			},
			validateFunc: func(summary string) {
				s.Equal("1 tasks, 1 skipped", summary)
			},
		},
		{
			name: "Failed only",
			tasks: []orchestrator.TaskResult{
				{Name: "a", Status: orchestrator.TaskStatusFailed},
			},
			validateFunc: func(summary string) {
				s.Equal("1 tasks, 1 failed", summary)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			report := &orchestrator.Report{
				Tasks:    tc.tasks,
				Duration: 5 * time.Second,
			}

			tc.validateFunc(report.Summary())
		})
	}
}

func (s *ResultPublicTestSuite) TestStatus() {
	tests := []struct {
		name         string
		results      map[string]*orchestrator.Result
		lookupName   string
		validateFunc func(orchestrator.TaskStatus)
	}{
		{
			name: "Returns TaskStatusChanged for changed result",
			results: map[string]*orchestrator.Result{
				"step-a": {
					Changed: true,
					Status:  orchestrator.TaskStatusChanged,
				},
			},
			lookupName: "step-a",
			validateFunc: func(status orchestrator.TaskStatus) {
				s.Equal(orchestrator.TaskStatusChanged, status)
			},
		},
		{
			name: "Returns TaskStatusUnchanged for unchanged result",
			results: map[string]*orchestrator.Result{
				"step-a": {
					Changed: false,
					Status:  orchestrator.TaskStatusUnchanged,
				},
			},
			lookupName: "step-a",
			validateFunc: func(status orchestrator.TaskStatus) {
				s.Equal(orchestrator.TaskStatusUnchanged, status)
			},
		},
		{
			name: "Returns TaskStatusSkipped for skipped result",
			results: map[string]*orchestrator.Result{
				"step-a": {
					Status: orchestrator.TaskStatusSkipped,
				},
			},
			lookupName: "step-a",
			validateFunc: func(status orchestrator.TaskStatus) {
				s.Equal(orchestrator.TaskStatusSkipped, status)
			},
		},
		{
			name: "Returns TaskStatusFailed for failed result",
			results: map[string]*orchestrator.Result{
				"step-a": {
					Status: orchestrator.TaskStatusFailed,
				},
			},
			lookupName: "step-a",
			validateFunc: func(status orchestrator.TaskStatus) {
				s.Equal(orchestrator.TaskStatusFailed, status)
			},
		},
		{
			name:       "Returns TaskStatusUnknown for missing result",
			results:    map[string]*orchestrator.Result{},
			lookupName: "nonexistent",
			validateFunc: func(status orchestrator.TaskStatus) {
				s.Equal(orchestrator.TaskStatusUnknown, status)
			},
		},
		{
			name: "Returns TaskStatusUnknown for a result with no status",
			results: map[string]*orchestrator.Result{
				"step-a": {},
			},
			lookupName: "step-a",
			validateFunc: func(status orchestrator.TaskStatus) {
				s.Equal(orchestrator.TaskStatusUnknown, status)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			r := orchestrator.NewResults(tc.results)
			tc.validateFunc(r.Status(tc.lookupName))
		})
	}
}

func (s *ResultPublicTestSuite) TestChanged() {
	tests := []struct {
		name         string
		results      map[string]*orchestrator.Result
		lookupName   string
		validateFunc func(bool)
	}{
		{
			name: "Returns true when step reported changes",
			results: map[string]*orchestrator.Result{
				"deploy": {Changed: true, Status: orchestrator.TaskStatusChanged},
			},
			lookupName: "deploy",
			validateFunc: func(changed bool) {
				s.True(changed)
			},
		},
		{
			name: "Returns false when step did not report changes",
			results: map[string]*orchestrator.Result{
				"deploy": {Changed: false, Status: orchestrator.TaskStatusUnchanged},
			},
			lookupName: "deploy",
			validateFunc: func(changed bool) {
				s.False(changed)
			},
		},
		{
			name:       "Returns false when step not found",
			results:    map[string]*orchestrator.Result{},
			lookupName: "nonexistent",
			validateFunc: func(changed bool) {
				s.False(changed)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			r := orchestrator.NewResults(tc.results)
			tc.validateFunc(r.Changed(tc.lookupName))
		})
	}
}

func (s *ResultPublicTestSuite) TestHostResults() {
	tests := []struct {
		name         string
		results      map[string]*orchestrator.Result
		lookupName   string
		validateFunc func([]orchestrator.HostResult)
	}{
		{
			name: "Returns per-host results",
			results: map[string]*orchestrator.Result{
				"deploy": {
					Changed: true,
					Status:  orchestrator.TaskStatusChanged,
					HostResults: []orchestrator.HostResult{
						{
							Hostname: "web-01",
							Changed:  true,
							Data: map[string]any{
								"stdout": "deployed",
							},
						},
						{
							Hostname: "web-02",
							Changed:  false,
							Error:    "timeout",
						},
					},
				},
			},
			lookupName: "deploy",
			validateFunc: func(hrs []orchestrator.HostResult) {
				s.Require().Len(hrs, 2)
				s.Equal("web-01", hrs[0].Hostname)
				s.True(hrs[0].Changed)
				s.Empty(hrs[0].Error)
				s.Equal("web-02", hrs[1].Hostname)
				s.Equal("timeout", hrs[1].Error)
			},
		},
		{
			name:       "Returns nil for missing step",
			results:    map[string]*orchestrator.Result{},
			lookupName: "nonexistent",
			validateFunc: func(hrs []orchestrator.HostResult) {
				s.Nil(hrs)
			},
		},
		{
			name: "Returns nil for unicast result",
			results: map[string]*orchestrator.Result{
				"get-host": {
					Changed: false,
					Status:  orchestrator.TaskStatusUnchanged,
				},
			},
			lookupName: "get-host",
			validateFunc: func(hrs []orchestrator.HostResult) {
				s.Nil(hrs)
			},
		},
		{
			name: "with status fields",
			results: map[string]*orchestrator.Result{
				"deploy": {
					HostResults: []orchestrator.HostResult{
						{Hostname: "web-01", Status: "ok", Changed: true},
						{Hostname: "web-02", Status: "skipped", Error: "unsupported"},
						{Hostname: "web-03", Status: "failed", Error: "permission denied"},
					},
				},
			},
			lookupName: "deploy",
			validateFunc: func(hrs []orchestrator.HostResult) {
				s.Require().Len(hrs, 3)
				s.Equal("ok", hrs[0].Status)
				s.True(hrs[0].Changed)
				s.Equal("skipped", hrs[1].Status)
				s.Equal("unsupported", hrs[1].Error)
				s.Equal("failed", hrs[2].Status)
				s.Equal("permission denied", hrs[2].Error)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			r := orchestrator.NewResults(tc.results)

			tc.validateFunc(r.HostResults(tc.lookupName))
		})
	}
}

func (s *ResultPublicTestSuite) TestHostResultDecode() {
	tests := []struct {
		name         string
		hostResult   orchestrator.HostResult
		target       any
		validateFunc func(osapi.CommandResult, error)
	}{
		{
			name: "Decodes host result data into typed struct",
			hostResult: orchestrator.HostResult{
				Hostname: "web-01",
				Changed:  true,
				Data: map[string]any{
					"stdout":    "hello",
					"stderr":    "",
					"exit_code": float64(0),
				},
			},
			validateFunc: func(cmd osapi.CommandResult, err error) {
				s.Require().NoError(err)
				s.Equal("hello", cmd.Stdout)
				s.Equal(0, cmd.ExitCode)
			},
		},
		{
			name: "Returns error for unmarshalable data",
			hostResult: orchestrator.HostResult{
				Data: map[string]any{"fn": func() {}},
			},
			validateFunc: func(_ osapi.CommandResult, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "marshal host result data")
			},
		},
		{
			name: "Returns error when decode target is invalid",
			hostResult: orchestrator.HostResult{
				Data: map[string]any{"stdout": "hello"},
			},
			target: &struct{ Stdout chan int }{},
			validateFunc: func(_ osapi.CommandResult, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "decode host result data")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var cmd osapi.CommandResult

			target := tc.target
			if target == nil {
				target = &cmd
			}

			tc.validateFunc(cmd, tc.hostResult.Decode(target))
		})
	}
}

func (s *ResultPublicTestSuite) TestReportDecode() {
	tests := []struct {
		name         string
		tasks        []orchestrator.TaskResult
		lookupName   string
		target       any
		validateFunc func(osapi.CommandResult, error)
	}{
		{
			name: "Decodes task result from report",
			tasks: []orchestrator.TaskResult{
				{
					Name:    "run-cmd",
					Status:  orchestrator.TaskStatusChanged,
					Changed: true,
					Data: map[string]any{
						"stdout":    "hello",
						"exit_code": float64(0),
					},
				},
			},
			lookupName: "run-cmd",
			validateFunc: func(cmd osapi.CommandResult, err error) {
				s.Require().NoError(err)
				s.Equal("hello", cmd.Stdout)
				s.Equal(0, cmd.ExitCode)
			},
		},
		{
			name: "Decodes from host results when present",
			tasks: []orchestrator.TaskResult{
				{
					Name:    "run-cmd",
					Status:  orchestrator.TaskStatusChanged,
					Changed: true,
					Data:    map[string]any{"results": []any{}},
					HostResults: []orchestrator.HostResult{
						{
							Hostname: "web-01",
							Data: map[string]any{
								"stdout":    "hello from host",
								"exit_code": float64(0),
							},
						},
					},
				},
			},
			lookupName: "run-cmd",
			validateFunc: func(cmd osapi.CommandResult, err error) {
				s.Require().NoError(err)
				s.Equal("hello from host", cmd.Stdout)
				s.Equal(0, cmd.ExitCode)
			},
		},
		{
			name: "Returns error when more than one host answered",
			tasks: []orchestrator.TaskResult{
				{
					Name:   "run-cmd",
					Status: orchestrator.TaskStatusChanged,
					HostResults: []orchestrator.HostResult{
						{Hostname: "web-01", Data: map[string]any{"stdout": "one"}},
						{Hostname: "web-02", Data: map[string]any{"stdout": "two"}},
					},
				},
			},
			lookupName: "run-cmd",
			validateFunc: func(_ osapi.CommandResult, err error) {
				s.ErrorContains(err, `"run-cmd" has 2 host results`)
			},
		},
		{
			name:       "Returns error for missing task",
			tasks:      []orchestrator.TaskResult{},
			lookupName: "nonexistent",
			validateFunc: func(_ osapi.CommandResult, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "no result for")
			},
		},
		{
			name: "Returns error for nil data",
			tasks: []orchestrator.TaskResult{
				{
					Name:   "no-data",
					Status: orchestrator.TaskStatusSkipped,
				},
			},
			lookupName: "no-data",
			validateFunc: func(_ osapi.CommandResult, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "no result data for")
			},
		},
		{
			name: "Returns error when marshal fails",
			tasks: []orchestrator.TaskResult{
				{
					Name:   "bad-marshal",
					Status: orchestrator.TaskStatusChanged,
					Data:   map[string]any{"fn": func() {}},
				},
			},
			lookupName: "bad-marshal",
			validateFunc: func(_ osapi.CommandResult, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "marshal result data")
			},
		},
		{
			name: "Returns error when decode target is invalid",
			tasks: []orchestrator.TaskResult{
				{
					Name:   "bad-decode",
					Status: orchestrator.TaskStatusChanged,
					Data:   map[string]any{"stdout": "hello"},
				},
			},
			lookupName: "bad-decode",
			target:     &struct{ Stdout chan int }{},
			validateFunc: func(_ osapi.CommandResult, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "decode result data")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			report := &orchestrator.Report{
				Tasks: tc.tasks,
			}

			var cmd osapi.CommandResult

			target := tc.target
			if target == nil {
				target = &cmd
			}

			tc.validateFunc(cmd, report.Decode(tc.lookupName, target))
		})
	}
}

func TestResultPublicTestSuite(
	t *testing.T,
) {
	suite.Run(t, new(ResultPublicTestSuite))
}
