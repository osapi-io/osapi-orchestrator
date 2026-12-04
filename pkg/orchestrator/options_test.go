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
	"testing"
	"time"

	"github.com/stretchr/testify/suite"

	"github.com/osapi-io/osapi-orchestrator/internal/engine"
)

type OptionsTestSuite struct {
	suite.Suite
}

func (s *OptionsTestSuite) TestToSDKStrategy() {
	tests := []struct {
		name         string
		input        ErrorStrategy
		validateFunc func(got engine.ErrorStrategy)
	}{
		{
			name:  "StopAll maps to SDK StopAll",
			input: StopAll,
			validateFunc: func(got engine.ErrorStrategy) {
				s.Equal(engine.StopAll, got)
			},
		},
		{
			name:  "Continue maps to SDK Continue",
			input: Continue,
			validateFunc: func(got engine.ErrorStrategy) {
				s.Equal(engine.Continue, got)
			},
		},
		{
			name:  "Unknown defaults to SDK StopAll",
			input: ErrorStrategy(99),
			validateFunc: func(got engine.ErrorStrategy) {
				s.Equal(engine.StopAll, got)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			tc.validateFunc(toSDKStrategy(tc.input))
		})
	}
}

func (s *OptionsTestSuite) TestEnginePolicy() {
	tests := []struct {
		name         string
		opts         []RetryOption
		validateFunc func(count int, initial, maxInterval time.Duration)
	}{
		{
			name: "a Retry with no backoff waits 1s, up to 30s",
			validateFunc: func(count int, initial, maxInterval time.Duration) {
				s.Equal(3, count)
				s.Equal(time.Second, initial)
				s.Equal(30*time.Second, maxInterval)
			},
		},
		{
			name: "a backoff of 0 uses the default initial interval",
			opts: []RetryOption{WithBackoff(0, 0)},
			validateFunc: func(count int, initial, maxInterval time.Duration) {
				s.Equal(3, count)
				s.Equal(time.Second, initial)
				s.Equal(time.Duration(0), maxInterval)
			},
		},
		{
			name: "WithBackoff sets both intervals",
			opts: []RetryOption{WithBackoff(2*time.Second, time.Minute)},
			validateFunc: func(count int, initial, maxInterval time.Duration) {
				s.Equal(3, count)
				s.Equal(2*time.Second, initial)
				s.Equal(time.Minute, maxInterval)
			},
		},
	}

	restore := SetRetryDefaultsForTest(time.Second, 30*time.Second)
	defer restore()

	for _, tc := range tests {
		s.Run(tc.name, func() {
			policy := enginePolicy(3, tc.opts)
			initial, maxInterval := policy.Intervals()

			tc.validateFunc(policy.Count(), initial, maxInterval)
		})
	}
}

func (s *OptionsTestSuite) TestWithBackoff() {
	tests := []struct {
		name         string
		initial      time.Duration
		maxInterval  time.Duration
		validateFunc func(cfg *retryConfig)
	}{
		{
			name:        "Sets custom intervals",
			initial:     2 * time.Second,
			maxInterval: 30 * time.Second,
			validateFunc: func(cfg *retryConfig) {
				s.Equal(2*time.Second, cfg.initialInterval)
				s.Equal(30*time.Second, cfg.maxInterval)
			},
		},
		{
			name:        "Sets short intervals",
			initial:     100 * time.Millisecond,
			maxInterval: 5 * time.Second,
			validateFunc: func(cfg *retryConfig) {
				s.Equal(100*time.Millisecond, cfg.initialInterval)
				s.Equal(5*time.Second, cfg.maxInterval)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			cfg := &retryConfig{}
			WithBackoff(tc.initial, tc.maxInterval)(cfg)

			tc.validateFunc(cfg)
		})
	}
}

func TestOptionsTestSuite(
	t *testing.T,
) {
	suite.Run(t, new(OptionsTestSuite))
}
