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
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/osapi-io/osapi-orchestrator/internal/engine"
)

// Result is the outcome of one run of a step. A TaskFunc returns it.
type Result struct {
	JobID   string
	Changed bool
	Data    map[string]any
	// Status is the outcome that a guard reads. Run sets it from Changed
	// and the error, so a TaskFunc leaves it empty.
	Status      TaskStatus
	JobDuration time.Duration
	HostResults []HostResult
}

// TaskResult records the full execution details of a step in a Report.
type TaskResult struct {
	JobID       string
	Name        string
	Status      TaskStatus
	Changed     bool
	Duration    time.Duration
	JobDuration time.Duration
	Error       error
	// Reason is why a skipped step did not run.
	Reason      string
	Data        map[string]any
	HostResults []HostResult
}

// Results provides access to completed step results inside When guards.
type Results struct {
	results engine.Results
}

// NewResults creates a Results from the result of each step, by name.
// Intended for a test of a guard or of a TaskFunc.
func NewResults(
	results map[string]*Result,
) Results {
	in := make(engine.Results, len(results))
	for name, r := range results {
		in[name] = toEngineResult(r)
	}

	return Results{results: in}
}

// TaskStatus represents the outcome of a step.
type TaskStatus string

const (
	// TaskStatusUnknown indicates the step was not found or has not run.
	TaskStatusUnknown TaskStatus = ""
	// TaskStatusChanged indicates the step ran and reported changes.
	TaskStatusChanged = TaskStatus(engine.StatusChanged)
	// TaskStatusUnchanged indicates the step ran with no changes.
	TaskStatusUnchanged = TaskStatus(engine.StatusUnchanged)
	// TaskStatusSkipped indicates the step was skipped.
	TaskStatusSkipped = TaskStatus(engine.StatusSkipped)
	// TaskStatusFailed indicates the step failed.
	TaskStatusFailed = TaskStatus(engine.StatusFailed)
)

// Status returns the terminal status of a completed dependency step.
func (r Results) Status(
	name string,
) TaskStatus {
	result := r.results.Get(name)
	if result == nil {
		return TaskStatusUnknown
	}

	return TaskStatus(result.Status)
}

// Changed returns whether the named step reported changes. Returns
// false if the step is not found or did not report changes.
func (r Results) Changed(
	name string,
) bool {
	result := r.results.Get(name)

	return result != nil && result.Changed
}

// HostResult represents a single host's response within a broadcast
// operation. Data is the host's row as the osapi SDK encodes it to JSON,
// so a field that the SDK tags omitempty is absent when it is zero, such
// as an exit_code of 0 or an empty stdout. To read a field whatever its
// value, Decode the row into the SDK's type.
type HostResult struct {
	Hostname string
	Status   string
	Changed  bool
	Error    string
	Data     map[string]any
}

// Decode unmarshals host-specific data into a typed result struct.
func (h HostResult) Decode(
	v any,
) error {
	b, err := json.Marshal(h.Data)
	if err != nil {
		return fmt.Errorf("marshal host result data: %w", err)
	}

	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("decode host result data: %w", err)
	}

	return nil
}

// HostResults returns per-host results for a broadcast operation.
// Returns nil for unicast operations or unknown step names.
func (r Results) HostResults(
	name string,
) []HostResult {
	result := r.results.Get(name)
	if result == nil {
		return nil
	}

	return toHostResults(result.HostResults)
}

// toHostResults converts the engine's host results, or gives nil when
// there are none. A list operation has one host result for each item on
// each host.
func toHostResults(
	in []engine.HostResult,
) []HostResult {
	if len(in) == 0 {
		return nil
	}

	hrs := make([]HostResult, len(in))
	for i, hr := range in {
		hrs[i] = HostResult(hr)
	}

	return hrs
}

// toEngineResult converts the result of a TaskFunc for the engine. A nil
// result stays nil, which the engine reports as the error of the step.
func toEngineResult(
	r *Result,
) *engine.Result {
	if r == nil {
		return nil
	}

	hrs := make([]engine.HostResult, len(r.HostResults))
	for i, hr := range r.HostResults {
		hrs[i] = engine.HostResult(hr)
	}

	return &engine.Result{
		JobID:       r.JobID,
		Changed:     r.Changed,
		Data:        r.Data,
		Status:      engine.Status(r.Status),
		JobDuration: r.JobDuration,
		HostResults: hrs,
	}
}

// toReport converts the engine's report.
func toReport(
	r *engine.Report,
) *Report {
	tasks := make([]TaskResult, len(r.Tasks))
	for i, t := range r.Tasks {
		tasks[i] = TaskResult{
			JobID:       t.JobID,
			Name:        t.Name,
			Status:      TaskStatus(t.Status),
			Changed:     t.Changed,
			Duration:    t.Duration,
			JobDuration: t.JobDuration,
			Error:       t.Error,
			Reason:      t.Reason,
			Data:        t.Data,
			HostResults: toHostResults(t.HostResults),
		}
	}

	return &Report{Tasks: tasks, Duration: r.Duration}
}

// StructToMap converts a struct to map[string]any using its JSON tags.
// Useful in TaskFunc callbacks to populate Result.Data from SDK types. It
// returns an error when the value cannot be encoded as a JSON object.
func StructToMap(
	v any,
) (map[string]any, error) {
	return engine.StructToMap(v)
}

// Decode retrieves the result of a named step and decodes it into
// the given typed struct.
//
// For a collection operation (CommandExec, HostnameGet, etc.) with one
// host result, Decode decodes that host's data. A step with more than
// one host result, such as a broadcast to _all or a list, is an error:
// read each one with HostResults and HostResult.Decode. For a
// non-collection operation (TaskFunc, FileChanged, etc.), it decodes
// from the step's top-level data.
func (r Results) Decode(
	name string,
	v any,
) error {
	result := r.results.Get(name)
	if result == nil {
		return fmt.Errorf("no result for %q", name)
	}

	return decodeData(name, result.Data, toHostResults(result.HostResults), v)
}

// decodeData decodes the data of a step: the data of its one host
// result, or its top-level data when it has no host results.
func decodeData(
	name string,
	data map[string]any,
	hosts []HostResult,
	v any,
) error {
	switch len(hosts) {
	case 0:
	case 1:
		data = hosts[0].Data
	default:
		return fmt.Errorf(
			"%q has %d host results: read them with HostResults",
			name,
			len(hosts),
		)
	}

	if data == nil {
		return fmt.Errorf("no result data for %q", name)
	}

	b, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("marshal result data: %w", err)
	}

	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("decode result data: %w", err)
	}

	return nil
}

// Report summarizes plan execution.
type Report struct {
	Tasks    []TaskResult
	Duration time.Duration
}

// Decode retrieves the result of a named task from the report
// and decodes it into the given typed struct.
//
// As Results.Decode does, it decodes the data of the one host result of a
// step, or the step's top-level data when it has no host results. A step
// with more than one host result is an error: read each one with
// HostResults.
func (r *Report) Decode(
	name string,
	v any,
) error {
	for _, t := range r.Tasks {
		if t.Name == name {
			return decodeData(name, t.Data, t.HostResults, v)
		}
	}

	return fmt.Errorf("no result for %q", name)
}

// Summary returns a human-readable summary of the plan execution.
func (r *Report) Summary() string {
	counts := make(map[TaskStatus]int)
	for _, t := range r.Tasks {
		counts[t.Status]++
	}

	parts := []string{fmt.Sprintf("%d tasks", len(r.Tasks))}
	for _, status := range []TaskStatus{
		TaskStatusChanged,
		TaskStatusUnchanged,
		TaskStatusSkipped,
		TaskStatusFailed,
	} {
		if counts[status] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", counts[status], status))
		}
	}

	return strings.Join(parts, ", ")
}

// HostResults returns the host results of a named task in the report: one
// for each host, or one for each item on each host for a list operation
// such as InterfaceList. Returns nil for an unknown name or a task with no
// host results.
func (r *Report) HostResults(
	name string,
) []HostResult {
	for _, t := range r.Tasks {
		if t.Name == name {
			return t.HostResults
		}
	}

	return nil
}
