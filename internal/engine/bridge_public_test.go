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
	"fmt"
	"testing"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"
	"github.com/stretchr/testify/suite"

	"github.com/osapi-io/osapi-orchestrator/internal/engine"
)

type BridgePublicTestSuite struct {
	suite.Suite
}

func TestBridgePublicTestSuite(t *testing.T) {
	suite.Run(t, new(BridgePublicTestSuite))
}

type testStruct struct {
	Name  string `json:"name"`
	Value int    `json:"value"`
}

type testNested struct {
	Label string     `json:"label"`
	Inner testStruct `json:"inner"`
}

func (s *BridgePublicTestSuite) TestStructToMap() {
	tests := []struct {
		name         string
		setupFn      func()
		teardownFn   func()
		input        any
		validateFunc func(m map[string]any, err error)
	}{
		{
			name:  "converts struct with json tags to map",
			input: testStruct{Name: "web-01", Value: 42},
			validateFunc: func(m map[string]any, err error) {
				s.Require().NoError(err)
				s.Require().NotNil(m)
				s.Equal("web-01", m["name"])
				s.Equal(float64(42), m["value"])
			},
		},
		{
			name:  "returns nil for nil input",
			input: nil,
			validateFunc: func(m map[string]any, err error) {
				s.NoError(err)
				s.Nil(m)
			},
		},
		{
			name: "handles nested structs",
			input: testNested{
				Label: "parent",
				Inner: testStruct{Name: "child", Value: 7},
			},
			validateFunc: func(m map[string]any, err error) {
				s.Require().NoError(err)
				s.Require().NotNil(m)
				s.Equal("parent", m["label"])

				inner, ok := m["inner"].(map[string]any)
				s.Require().True(ok)
				s.Equal("child", inner["name"])
				s.Equal(float64(7), inner["value"])
			},
		},
		{
			name: "converts SDK type with json tags",
			input: osapi.HostnameResult{
				Hostname: "web-01",
				Changed:  true,
			},
			validateFunc: func(m map[string]any, err error) {
				s.Require().NoError(err)
				s.Require().NotNil(m)
				s.Equal("web-01", m["hostname"])
				s.Equal(true, m["changed"])
			},
		},
		{
			name:  "returns the error of input that JSON cannot encode",
			input: make(chan int),
			validateFunc: func(m map[string]any, err error) {
				s.ErrorContains(err, "encode chan int:")
				s.Nil(m)
			},
		},
		{
			name: "returns the error when decoding fails",
			setupFn: func() {
				engine.SetJSONUnmarshalFn(func(
					_ []byte,
					_ any,
				) error {
					return fmt.Errorf("forced unmarshal error")
				})
			},
			teardownFn: engine.ResetJSONUnmarshalFn,
			input:      testStruct{Name: "test"},
			validateFunc: func(m map[string]any, err error) {
				s.ErrorContains(err, "forced unmarshal error")
				s.Nil(m)
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			if tt.setupFn != nil {
				tt.setupFn()
			}
			if tt.teardownFn != nil {
				defer tt.teardownFn()
			}

			tt.validateFunc(engine.StructToMap(tt.input))
		})
	}
}

func (s *BridgePublicTestSuite) TestHostFailed() {
	tests := []struct {
		name         string
		hr           engine.HostResult
		validateFunc func(got bool)
	}{
		{
			name: "ok is not a failure",
			hr:   engine.HostResult{Status: "ok"},
			validateFunc: func(got bool) {
				s.False(got)
			},
		},
		{
			name: "failed is a failure",
			hr:   engine.HostResult{Status: "failed"},
			validateFunc: func(got bool) {
				s.True(got)
			},
		},
		{
			name: "skipped is not a failure, though it carries an error",
			hr:   engine.HostResult{Status: "skipped", Error: "unsupported"},
			validateFunc: func(got bool) {
				s.False(got)
			},
		},
		{
			name: "not_found is not a failure, though it carries an error",
			hr:   engine.HostResult{Status: "not_found", Error: "service not found: nginx"},
			validateFunc: func(got bool) {
				s.False(got)
			},
		},
		{
			name: "timeout is a failure",
			hr:   engine.HostResult{Status: "timeout"},
			validateFunc: func(got bool) {
				s.True(got)
			},
		},
		{
			name: "an error with no status is a failure",
			hr:   engine.HostResult{Error: "boom"},
			validateFunc: func(got bool) {
				s.True(got)
			},
		},
		{
			name: "no status and no error is not a failure",
			hr:   engine.HostResult{},
			validateFunc: func(got bool) {
				s.False(got)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			tc.validateFunc(engine.HostFailed(tc.hr))
		})
	}
}

func (s *BridgePublicTestSuite) TestCollectionResult() {
	mapper := func(r osapi.HostnameResult) (engine.HostResult, error) {
		return engine.HostResult{
			Hostname: r.Hostname,
			Changed:  r.Changed,
			Error:    r.Error,
		}, nil
	}

	tests := []struct {
		name         string
		col          osapi.Collection[osapi.HostnameResult]
		rawJSON      []byte
		setupFn      func()
		toHost       func(osapi.HostnameResult) (engine.HostResult, error)
		validateFunc func(*engine.Result, error)
	}{
		{
			name: "single result with auto-populated data",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "web-01", Changed: false},
				},
				JobID: "job-123",
			},
			toHost: mapper,
			validateFunc: func(result *engine.Result, err error) {
				s.NoError(err)
				s.Require().NotNil(result)
				s.Equal("job-123", result.JobID)
				s.False(result.Changed)
				s.Require().Len(result.HostResults, 1)

				hr := result.HostResults[0]
				s.Equal("web-01", hr.Hostname)
				s.False(hr.Changed)
				s.Require().NotNil(hr.Data)
				s.Equal("web-01", hr.Data["hostname"])
			},
		},
		{
			name: "multiple results with changed true when any host changed",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "web-01", Changed: false},
					{Hostname: "web-02", Changed: true},
				},
				JobID: "job-456",
			},
			toHost: mapper,
			validateFunc: func(result *engine.Result, err error) {
				s.NoError(err)
				s.Require().NotNil(result)
				s.Equal("job-456", result.JobID)
				s.True(result.Changed)
				s.Len(result.HostResults, 2)
				s.False(result.HostResults[0].Changed)
				s.True(result.HostResults[1].Changed)
			},
		},
		{
			name: "a host that timed out fails the step, with its reason",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "web-01"},
					{Hostname: "web-02"},
				},
				JobID: "job-timeout",
			},
			toHost: func(r osapi.HostnameResult) (engine.HostResult, error) {
				status := "ok"
				if r.Hostname == "web-02" {
					status = "timeout"
				}

				return engine.HostResult{Hostname: r.Hostname, Status: status}, nil
			},
			validateFunc: func(result *engine.Result, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "1 of 2 hosts failed")
				s.Contains(err.Error(), "web-02: the host did not answer")
				s.Require().NotNil(result)
				s.Len(result.HostResults, 2)
			},
		},
		{
			name: "empty results returns result with empty host results",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{},
				JobID:   "job-789",
			},
			toHost: mapper,
			validateFunc: func(result *engine.Result, err error) {
				s.NoError(err)
				s.Require().NotNil(result)
				s.Equal("job-789", result.JobID)
				s.False(result.Changed)
				s.Empty(result.HostResults)
			},
		},
		{
			name: "data auto-populated via StructToMap when mapper leaves it nil",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "db-01", Changed: false, Error: "timeout"},
				},
				JobID: "job-auto",
			},
			toHost: func(r osapi.HostnameResult) (engine.HostResult, error) {
				return engine.HostResult{
					Hostname: r.Hostname,
					Changed:  r.Changed,
					Error:    r.Error,
				}, nil
			},
			validateFunc: func(result *engine.Result, err error) {
				s.EqualError(err, "1 of 1 hosts failed: db-01: timeout")
				s.Require().NotNil(result)
				hr := result.HostResults[0]
				s.Require().NotNil(hr.Data)
				s.Equal("db-01", hr.Data["hostname"])
				s.Equal("timeout", hr.Data["error"])
			},
		},
		{
			name: "a failed host fails the step and keeps the partial result",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "web-01", Changed: true},
					{Hostname: "web-02", Status: "failed"},
					{Hostname: "web-03", Status: "skipped", Error: "unsupported"},
				},
				JobID: "job-partial",
			},
			toHost: func(r osapi.HostnameResult) (engine.HostResult, error) {
				return engine.HostResult{
					Hostname: r.Hostname,
					Status:   string(r.Status),
					Changed:  r.Changed,
					Error:    r.Error,
				}, nil
			},
			validateFunc: func(result *engine.Result, err error) {
				// A skipped host is not a failure; a failed host with no
				// error gives its status.
				s.EqualError(err, "1 of 3 hosts failed: web-02: failed")
				s.Require().NotNil(result)
				s.True(result.Changed)
				s.Len(result.HostResults, 3)
			},
		},
		{
			name: "data preserved when mapper sets it explicitly",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "app-01", Changed: true},
				},
				JobID: "job-explicit",
			},
			toHost: func(r osapi.HostnameResult) (engine.HostResult, error) {
				return engine.HostResult{
					Hostname: r.Hostname,
					Changed:  r.Changed,
					Data:     map[string]any{"custom": "value"},
				}, nil
			},
			validateFunc: func(result *engine.Result, err error) {
				s.NoError(err)
				s.Require().NotNil(result)
				hr := result.HostResults[0]
				s.Require().NotNil(hr.Data)
				s.Equal("value", hr.Data["custom"])
				_, hasHostname := hr.Data["hostname"]
				s.False(hasHostname)
			},
		},
		{
			name: "rawJSON populates Result.Data",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "web-01"},
				},
				JobID: "job-raw",
			},
			rawJSON: []byte(`{"job_id":"job-raw","results":[{"hostname":"web-01"}]}`),
			toHost:  mapper,
			validateFunc: func(result *engine.Result, err error) {
				s.NoError(err)
				s.Require().NotNil(result)
				s.Require().NotNil(result.Data)
				s.Equal("job-raw", result.Data["job_id"])
			},
		},
		{
			name: "nil rawJSON leaves Result.Data nil",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "web-01"},
				},
				JobID: "job-nil",
			},
			rawJSON: nil,
			toHost:  mapper,
			validateFunc: func(result *engine.Result, err error) {
				s.NoError(err)
				s.Require().NotNil(result)
				s.Nil(result.Data)
			},
		},
		{
			name: "the error of the mapper is the error of the step",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "web-01"},
				},
			},
			toHost: func(osapi.HostnameResult) (engine.HostResult, error) {
				return engine.HostResult{}, fmt.Errorf("forced mapper error")
			},
			validateFunc: func(result *engine.Result, err error) {
				s.EqualError(err, "host result: forced mapper error")
				s.Nil(result)
			},
		},
		{
			name: "a failed StructToMap of the data is the error of the step",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "web-01"},
				},
			},
			setupFn: func() {
				engine.SetJSONUnmarshalFn(func(
					_ []byte,
					_ any,
				) error {
					return fmt.Errorf("forced unmarshal error")
				})
			},
			toHost: mapper,
			validateFunc: func(result *engine.Result, err error) {
				s.ErrorContains(
					err,
					"host result data: decode client.HostnameResult: forced unmarshal error",
				)
				s.Nil(result)
			},
		},
		{
			name: "invalid rawJSON returns error",
			col: osapi.Collection[osapi.HostnameResult]{
				Results: []osapi.HostnameResult{
					{Hostname: "web-01"},
				},
				JobID: "job-bad",
			},
			rawJSON: []byte(`not valid json`),
			toHost:  mapper,
			validateFunc: func(result *engine.Result, err error) {
				s.Error(err)
				s.Nil(result)
			},
		},
	}

	for _, tt := range tests {
		s.Run(tt.name, func() {
			if tt.setupFn != nil {
				tt.setupFn()
				defer engine.ResetJSONUnmarshalFn()
			}

			tt.validateFunc(engine.CollectionResult(
				tt.col,
				tt.rawJSON,
				tt.toHost,
			))
		})
	}
}
