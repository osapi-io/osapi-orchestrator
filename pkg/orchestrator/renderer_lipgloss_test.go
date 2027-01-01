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

package orchestrator

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/osapi-io/osapi-orchestrator/internal/engine"
)

type RendererLipglossTestSuite struct {
	suite.Suite
}

func (s *RendererLipglossTestSuite) TestNewLipglossRenderer() {
	tests := []struct {
		name         string
		validateFunc func(r *lipglossRenderer)
	}{
		{
			name: "Creates valid renderer with non-nil writer",
			validateFunc: func(r *lipglossRenderer) {
				s.NotNil(r)
				s.NotNil(r.w)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			r := newLipglossRenderer()
			tc.validateFunc(r)
		})
	}
}

func (s *RendererLipglossTestSuite) TestPlanStart() {
	tests := []struct {
		name         string
		setupFunc    func(r *lipglossRenderer)
		validateFunc func(output string)
	}{
		{
			name: "Renders execution plan with each step and no separator line",
			setupFunc: func(r *lipglossRenderer) {
				r.PlanStart(engine.PlanSummary{
					TotalTasks: 3,
					Steps: []engine.StepSummary{
						{Tasks: []string{"health-check", "dns-update"}, Parallel: true},
						{Tasks: []string{"get-hostname"}, Parallel: false},
					},
				})
			},
			validateFunc: func(output string) {
				s.containsAll(
					output,
					"Execution Plan",
					"Plan: 3 tasks, 2 steps",
					"Step 1 (parallel): health-check, dns-update",
					"Step 2 (sequential): get-hostname",
				)
				s.NotContains(output, "===")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var buf bytes.Buffer
			r := newLipglossRendererWithWriter(&buf)

			tc.setupFunc(r)

			tc.validateFunc(buf.String())
		})
	}
}

func (s *RendererLipglossTestSuite) TestPlanDone() {
	tests := []struct {
		name         string
		setupFunc    func(r *lipglossRenderer)
		validateFunc func(output string)
	}{
		{
			name: "Renders completion summary with counts and duration",
			setupFunc: func(r *lipglossRenderer) {
				r.PlanDone(&Report{
					Tasks: []TaskResult{
						{Name: "a", Status: TaskStatusChanged, Changed: true},
						{Name: "b", Status: TaskStatusUnchanged},
					},
					Duration: 287 * time.Millisecond,
				})
			},
			validateFunc: func(output string) {
				s.containsAll(
					output,
					"Complete:",
					"2 tasks",
					"1 changed",
					"1 unchanged",
					"287ms",
				)
				s.NotContains(output, "===")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var buf bytes.Buffer
			r := newLipglossRendererWithWriter(&buf)

			tc.setupFunc(r)

			tc.validateFunc(buf.String())
		})
	}
}

func (s *RendererLipglossTestSuite) TestLevelStart() {
	tests := []struct {
		name         string
		level        int
		tasks        []string
		parallel     bool
		validateFunc func(output string)
	}{
		{
			name:     "Sequential level shows sequential and its task",
			level:    0,
			tasks:    []string{"health-check"},
			parallel: false,
			validateFunc: func(output string) {
				s.containsAll(output, ">>> Step", "sequential", "health-check")
			},
		},
		{
			name:     "Parallel level shows parallel and each task",
			level:    1,
			tasks:    []string{"get-hostname", "get-disk"},
			parallel: true,
			validateFunc: func(output string) {
				s.containsAll(output, ">>> Step", "parallel", "get-hostname", "get-disk")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var buf bytes.Buffer
			r := newLipglossRendererWithWriter(&buf)

			r.LevelStart(tc.level, tc.tasks, tc.parallel)

			tc.validateFunc(buf.String())
		})
	}
}

func (s *RendererLipglossTestSuite) TestLevelDone() {
	tests := []struct {
		name         string
		level        int
		changed      int
		total        int
		parallel     bool
		validateFunc func(output string)
	}{
		{
			name:     "No changes sequential shows step end and changed count",
			level:    0,
			changed:  0,
			total:    2,
			parallel: false,
			validateFunc: func(output string) {
				s.containsAll(output, "<<< Step", "changed")
			},
		},
		{
			name:     "Some changes parallel shows step end and changed count",
			level:    1,
			changed:  1,
			total:    3,
			parallel: true,
			validateFunc: func(output string) {
				s.containsAll(output, "<<< Step", "changed")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var buf bytes.Buffer
			r := newLipglossRendererWithWriter(&buf)

			r.LevelDone(tc.level, tc.changed, tc.total, tc.parallel)

			tc.validateFunc(buf.String())
		})
	}
}

func (s *RendererLipglossTestSuite) TestTaskStart() {
	tests := []struct {
		name         string
		callFunc     func(r *lipglossRenderer)
		validateFunc func(output string)
	}{
		{
			name: "Renders start tag and details",
			callFunc: func(r *lipglossRenderer) {
				r.TaskStart("health-check", "target=_any")
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[start]", "health-check", "target=_any")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var buf bytes.Buffer
			r := newLipglossRendererWithWriter(&buf)

			tc.callFunc(r)

			tc.validateFunc(buf.String())
		})
	}
}

func (s *RendererLipglossTestSuite) TestTaskRetry() {
	tests := []struct {
		name         string
		callFunc     func(r *lipglossRenderer)
		validateFunc func(output string)
	}{
		{
			name: "Renders retry tag with attempt and error",
			callFunc: func(r *lipglossRenderer) {
				r.TaskRetry("run-command", 1, errors.New("timeout"))
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[retry]", "run-command", "attempt=1", "timeout")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var buf bytes.Buffer
			r := newLipglossRendererWithWriter(&buf)

			tc.callFunc(r)

			tc.validateFunc(buf.String())
		})
	}
}

func (s *RendererLipglossTestSuite) TestTaskSkip() {
	tests := []struct {
		name         string
		callFunc     func(r *lipglossRenderer)
		validateFunc func(output string)
	}{
		{
			name: "Renders skip tag with reason",
			callFunc: func(r *lipglossRenderer) {
				r.TaskSkip("whoami", "dependency failed")
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[skip]", "whoami", "dependency failed")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var buf bytes.Buffer
			r := newLipglossRendererWithWriter(&buf)

			tc.callFunc(r)

			tc.validateFunc(buf.String())
		})
	}
}

func (s *RendererLipglossTestSuite) TestTaskDone() {
	tests := []struct {
		name         string
		verbose      bool
		result       engine.TaskResult
		validateFunc func(output string)
	}{
		{
			name: "Unchanged task shows name, changed=false and duration",
			result: engine.TaskResult{
				Name:     "health-check",
				Status:   engine.StatusUnchanged,
				Changed:  false,
				Duration: 12 * time.Millisecond,
			},
			validateFunc: func(output string) {
				s.containsAll(output, "health-check", "changed=false", "12ms")
			},
		},
		{
			name: "Changed task shows name, changed=true and duration",
			result: engine.TaskResult{
				Name:     "run-command",
				Status:   engine.StatusChanged,
				Changed:  true,
				Duration: 230 * time.Millisecond,
			},
			validateFunc: func(output string) {
				s.containsAll(output, "run-command", "changed=true", "230ms")
			},
		},
		{
			name: "Failed task shows name and failed",
			result: engine.TaskResult{
				Name:     "bad-task",
				Status:   engine.StatusFailed,
				Changed:  false,
				Duration: 5 * time.Millisecond,
			},
			validateFunc: func(output string) {
				s.containsAll(output, "bad-task", "failed")
			},
		},
		{
			name: "Skipped task suppressed",
			result: engine.TaskResult{
				Name:     "skipped-task",
				Status:   engine.StatusSkipped,
				Duration: 1 * time.Millisecond,
			},
			validateFunc: func(output string) {
				s.Empty(output)
			},
		},
		{
			name: "Shows error message on failure",
			result: engine.TaskResult{
				Name:     "deploy",
				Status:   engine.StatusFailed,
				Duration: 45 * time.Millisecond,
				Error:    fmt.Errorf("command exited with code 1"),
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[failed]", "deploy", "command exited with code 1")
			},
		},
		{
			name: "No error line when error is nil",
			result: engine.TaskResult{
				Name:     "deploy",
				Status:   engine.StatusFailed,
				Duration: 45 * time.Millisecond,
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[failed]", "deploy")
			},
		},
		{
			name:    "Verbose shows stdout",
			verbose: true,
			result: engine.TaskResult{
				Name:     "run-cmd",
				Status:   engine.StatusChanged,
				Changed:  true,
				Duration: 100 * time.Millisecond,
				Data: map[string]any{
					"stdout":    "hello world",
					"exit_code": float64(0),
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[changed]", "stdout: hello world")
			},
		},
		{
			name: "Normal mode hides stdout",
			result: engine.TaskResult{
				Name:     "run-cmd",
				Status:   engine.StatusChanged,
				Changed:  true,
				Duration: 100 * time.Millisecond,
				Data: map[string]any{
					"stdout":    "hello world",
					"exit_code": float64(0),
				},
			},
			validateFunc: func(output string) {
				s.Contains(output, "[changed]")
				s.NotContains(output, "stdout:")
			},
		},
		{
			name:    "Verbose skips empty values",
			verbose: true,
			result: engine.TaskResult{
				Name:     "run-cmd",
				Status:   engine.StatusChanged,
				Changed:  true,
				Duration: 100 * time.Millisecond,
				Data: map[string]any{
					"stdout": "output",
					"stderr": "",
				},
			},
			validateFunc: func(output string) {
				s.Contains(output, "stdout: output")
				s.NotContains(output, "stderr:")
			},
		},
		{
			name: "Shows per-host results with bracketed hostnames",
			result: engine.TaskResult{
				Name:    "deploy-all",
				Status:  engine.StatusChanged,
				Changed: true,
				HostResults: []engine.HostResult{
					{Hostname: "web-01", Changed: true},
					{Hostname: "web-02", Changed: false, Error: "timeout"},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[web-01]", "[web-02]", "error: timeout")
			},
		},
		{
			name: "Host with status ok renders as ok",
			result: engine.TaskResult{
				Name:   "broadcast-ok",
				Status: engine.StatusUnchanged,
				HostResults: []engine.HostResult{
					{Hostname: "web-01", Status: "ok"},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[web-01]", "ok")
				s.containsNone(output, "skipped", "failed", "error:")
			},
		},
		{
			name: "Host with status skipped and error renders with skipped prefix",
			result: engine.TaskResult{
				Name:   "broadcast-skipped",
				Status: engine.StatusUnchanged,
				HostResults: []engine.HostResult{
					{Hostname: "darwin-01", Status: "skipped", Error: "unsupported"},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[darwin-01]", "skipped: unsupported")
				s.NotContains(output, "error: unsupported")
			},
		},
		{
			name: "Host with status skipped and no error renders as skipped",
			result: engine.TaskResult{
				Name:   "broadcast-skipped-no-err",
				Status: engine.StatusUnchanged,
				HostResults: []engine.HostResult{
					{Hostname: "darwin-02", Status: "skipped"},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[darwin-02]", "skipped")
				s.NotContains(output, "error:")
			},
		},
		{
			name: "Host with status not_found and error renders with not found prefix",
			result: engine.TaskResult{
				Name:   "get-service",
				Status: engine.StatusUnchanged,
				HostResults: []engine.HostResult{
					{Hostname: "web-01", Status: "not_found", Error: "service not found: nginx"},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[web-01]", "not found: service not found: nginx")
				s.NotContains(output, "error:")
			},
		},
		{
			name: "Host with status not_found and no error renders as not found",
			result: engine.TaskResult{
				Name:   "get-service-no-err",
				Status: engine.StatusUnchanged,
				HostResults: []engine.HostResult{
					{Hostname: "web-02", Status: "not_found"},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[web-02]", "not found")
				s.NotContains(output, "error:")
			},
		},
		{
			name: "Host with status pending renders its error, not as an error",
			result: engine.TaskResult{
				Name:   "update-dns",
				Status: engine.StatusChanged,
				HostResults: []engine.HostResult{
					{
						Hostname: "web-03",
						Status:   "pending",
						Error:    "pending: the rescue rolls the change back",
					},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[web-03]", "pending: the rescue rolls the change back")
				s.NotContains(output, "error:")
			},
		},
		{
			name: "Host with status failed and error renders with failed prefix",
			result: engine.TaskResult{
				Name:   "broadcast-failed",
				Status: engine.StatusFailed,
				HostResults: []engine.HostResult{
					{Hostname: "db-01", Status: "failed", Error: "permission denied"},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[db-01]", "failed: permission denied")
				s.NotContains(output, "error: permission denied")
			},
		},
		{
			name: "Host with status timeout and no error is not ok",
			result: engine.TaskResult{
				Name:   "broadcast-timeout",
				Status: engine.StatusFailed,
				HostResults: []engine.HostResult{
					{Hostname: "db-01", Status: "timeout"},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[db-01]", "timeout\n")
				s.containsNone(output, "ok")
			},
		},
		{
			name: "Host with empty status but error falls back to error prefix",
			result: engine.TaskResult{
				Name:   "broadcast-legacy",
				Status: engine.StatusFailed,
				HostResults: []engine.HostResult{
					{Hostname: "legacy-01", Error: "connection refused"},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[legacy-01]", "error: connection refused")
				s.containsNone(output, "skipped", "failed:")
			},
		},
		{
			name:    "Verbose shows per-host data and suppresses inline data",
			verbose: true,
			result: engine.TaskResult{
				Name:     "get-hostname-all",
				Status:   engine.StatusUnchanged,
				Duration: 1500 * time.Millisecond,
				Data: map[string]any{
					"hostname": "nerd",
				},
				HostResults: []engine.HostResult{
					{
						Hostname: "nerd",
						Data: map[string]any{
							"hostname": "nerd",
						},
					},
				},
			},
			validateFunc: func(output string) {
				s.Contains(output, "[nerd]")
				// Inline data is suppressed when per-host results
				// are present, the per-host section already shows it.
				s.NotContains(
					output,
					"             hostname: nerd\n             hostname: nerd",
				)
			},
		},
		{
			name: "Normal mode hides per-host data",
			result: engine.TaskResult{
				Name:   "get-hostname-all",
				Status: engine.StatusUnchanged,
				HostResults: []engine.HostResult{
					{
						Hostname: "nerd",
						Data: map[string]any{
							"hostname": "nerd",
						},
					},
				},
			},
			validateFunc: func(output string) {
				s.Contains(output, "[nerd]")
				s.NotContains(output, "hostname: nerd")
			},
		},
		{
			name: "No host results for non-broadcast",
			result: engine.TaskResult{
				Name:   "get-hostname",
				Status: engine.StatusUnchanged,
			},
			validateFunc: func(output string) {
				s.NotContains(output, "web-")
			},
		},
		{
			name:    "Verbose shows job ID when present",
			verbose: true,
			result: engine.TaskResult{
				JobID:    "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
				Name:     "set-dns",
				Status:   engine.StatusChanged,
				Changed:  true,
				Duration: 50 * time.Millisecond,
			},
			validateFunc: func(output string) {
				s.Contains(output, "job_id: aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
			},
		},
		{
			name: "Normal mode hides job ID",
			result: engine.TaskResult{
				JobID:    "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
				Name:     "set-dns",
				Status:   engine.StatusChanged,
				Changed:  true,
				Duration: 50 * time.Millisecond,
			},
			validateFunc: func(output string) {
				s.NotContains(output, "job_id:")
			},
		},
		{
			name:    "Verbose shows job duration when present",
			verbose: true,
			result: engine.TaskResult{
				Name:        "set-dns",
				Status:      engine.StatusChanged,
				Changed:     true,
				Duration:    50 * time.Millisecond,
				JobDuration: 30 * time.Millisecond,
			},
			validateFunc: func(output string) {
				s.Contains(output, "(job: 30ms)")
			},
		},
		{
			name:    "Verbose shows host data but skips internal keys",
			verbose: true,
			result: engine.TaskResult{
				Name:     "broadcast-cmd",
				Status:   engine.StatusChanged,
				Changed:  true,
				Duration: 100 * time.Millisecond,
				HostResults: []engine.HostResult{
					{
						Hostname: "web-01",
						Changed:  true,
						Data: map[string]any{
							"stdout":    "deployed",
							"exit_code": float64(0),
						},
					},
				},
			},
			validateFunc: func(output string) {
				s.containsAll(output, "[web-01]", "stdout: deployed")
				s.NotContains(output, "exit_code:")
			},
		},
		{
			name:    "Verbose prints the data in the order of its keys",
			verbose: true,
			result: engine.TaskResult{
				Name:     "run-cmd",
				Status:   engine.StatusChanged,
				Changed:  true,
				Duration: 100 * time.Millisecond,
				Data: map[string]any{
					"charlie": "3",
					"alpha":   "1",
					"delta":   "4",
					"bravo":   "2",
				},
			},
			validateFunc: func(output string) {
				s.containsInOrder(output, "alpha: 1", "bravo: 2", "charlie: 3", "delta: 4")
			},
		},
		{
			name:    "Verbose prints the data of each host in the order of its keys",
			verbose: true,
			result: engine.TaskResult{
				Name:     "get-all",
				Status:   engine.StatusUnchanged,
				Duration: 100 * time.Millisecond,
				HostResults: []engine.HostResult{
					{
						Hostname: "web-01",
						Data: map[string]any{
							"zone":   "b",
							"arch":   "arm64",
							"kernel": "6.8",
						},
					},
				},
			},
			validateFunc: func(output string) {
				s.containsInOrder(output, "arch: arm64", "kernel: 6.8", "zone: b")
			},
		},
		{
			name:    "Verbose hides job ID when empty",
			verbose: true,
			result: engine.TaskResult{
				Name:     "health-check",
				Status:   engine.StatusUnchanged,
				Duration: 10 * time.Millisecond,
			},
			validateFunc: func(output string) {
				s.NotContains(output, "job_id:")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var buf bytes.Buffer
			r := newLipglossRendererWithWriter(&buf)
			r.verbose = tc.verbose

			r.TaskDone(tc.result)

			tc.validateFunc(buf.String())
		})
	}
}

func (s *RendererLipglossTestSuite) TestFormatValue() {
	tests := []struct {
		name         string
		input        any
		validateFunc func(got string)
	}{
		{
			name:  "String value trimmed",
			input: "  hello world  ",
			validateFunc: func(got string) {
				s.Equal("hello world", got)
			},
		},
		{
			name:  "Empty string returns empty",
			input: "",
			validateFunc: func(got string) {
				s.Equal("", got)
			},
		},
		{
			name:  "Float64 whole number as integer",
			input: float64(42),
			validateFunc: func(got string) {
				s.Equal("42", got)
			},
		},
		{
			name:  "Float64 decimal to two places",
			input: float64(3.14159),
			validateFunc: func(got string) {
				s.Equal("3.14", got)
			},
		},
		{
			name:  "Bool true",
			input: true,
			validateFunc: func(got string) {
				s.Equal("true", got)
			},
		},
		{
			name:  "Bool false",
			input: false,
			validateFunc: func(got string) {
				s.Equal("false", got)
			},
		},
		{
			name:  "Slice shows item count",
			input: []any{"a", "b", "c"},
			validateFunc: func(got string) {
				s.Equal("[3 items]", got)
			},
		},
		{
			name:  "Empty slice shows zero items",
			input: []any{},
			validateFunc: func(got string) {
				s.Equal("[0 items]", got)
			},
		},
		{
			name:  "Map shows key=value pairs",
			input: map[string]any{"env": "prod"},
			validateFunc: func(got string) {
				s.Equal("env=prod", got)
			},
		},
		{
			name:  "Map shows key=value pairs in the order of their keys",
			input: map[string]any{"zone": "b", "arch": "arm64", "kernel": "6.8"},
			validateFunc: func(got string) {
				s.Equal("arch=arm64 kernel=6.8 zone=b", got)
			},
		},
		{
			name:  "Default type uses Sprintf",
			input: 42,
			validateFunc: func(got string) {
				s.Equal("42", got)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			tc.validateFunc(formatValue(tc.input))
		})
	}
}

func (s *RendererLipglossTestSuite) TestFormatDuration() {
	tests := []struct {
		name         string
		d            time.Duration
		validateFunc func(got string)
	}{
		{
			name: "Pure milliseconds",
			d:    942191541 * time.Nanosecond,
			validateFunc: func(got string) {
				s.Equal("942ms", got)
			},
		},
		{
			name: "Seconds with fractional ms",
			d:    1035578833 * time.Nanosecond,
			validateFunc: func(got string) {
				s.Equal("1.036s", got)
			},
		},
		{
			name: "Clean milliseconds unchanged",
			d:    230 * time.Millisecond,
			validateFunc: func(got string) {
				s.Equal("230ms", got)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			tc.validateFunc(formatDuration(tc.d))
		})
	}
}

func (s *RendererLipglossTestSuite) TestPadTag() {
	tests := []struct {
		name         string
		styled       string
		visibleLen   int
		validateFunc func(got string)
	}{
		{
			name:       "Short tag gets padded",
			styled:     "[ok]",
			visibleLen: 4,
			validateFunc: func(got string) {
				s.Equal("[ok]"+strings.Repeat(" ", tagWidth-4), got)
			},
		},
		{
			name:       "Exact width tag not padded",
			styled:     "[unchanged]",
			visibleLen: tagWidth,
			validateFunc: func(got string) {
				s.Equal("[unchanged]", got)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			tc.validateFunc(padTag(tc.styled, tc.visibleLen))
		})
	}
}

// containsAll asserts that output has each of want.
func (s *RendererLipglossTestSuite) containsAll(
	output string,
	want ...string,
) {
	for _, w := range want {
		s.Contains(output, w)
	}
}

// containsNone asserts that output has none of unwanted.
func (s *RendererLipglossTestSuite) containsNone(
	output string,
	unwanted ...string,
) {
	for _, u := range unwanted {
		s.NotContains(output, u)
	}
}

// containsInOrder asserts that output has each of want, each after the
// one before it.
func (s *RendererLipglossTestSuite) containsInOrder(
	output string,
	want ...string,
) {
	rest := output
	for _, w := range want {
		i := strings.Index(rest, w)
		s.Require().GreaterOrEqual(i, 0)
		rest = rest[i+len(w):]
	}
}

func TestRendererLipglossTestSuite(
	t *testing.T,
) {
	suite.Run(t, new(RendererLipglossTestSuite))
}
