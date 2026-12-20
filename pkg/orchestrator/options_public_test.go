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
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"
	"github.com/stretchr/testify/suite"

	"github.com/osapi-io/osapi-orchestrator/pkg/orchestrator"
)

type OptionsPublicTestSuite struct {
	suite.Suite
}

// roundTripFunc is a transport that answers without a controller.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f.
func (f roundTripFunc) RoundTrip(
	r *http.Request,
) (*http.Response, error) {
	return f(r)
}

// answer is the JSON response of a controller to r.
func answer(
	r *http.Request,
	status int,
	body string,
) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    r,
	}
}

func (s *OptionsPublicTestSuite) TestWithClientOptions() {
	tests := []struct {
		name         string
		run          func(o *orchestrator.Orchestrator) error
		validateFunc func(paths []string, err error)
	}{
		{
			name: "a step uses the transport",
			run: func(o *orchestrator.Orchestrator) error {
				o.AgentList()
				_, err := o.Run(context.Background())

				return err
			},
			validateFunc: func(paths []string, err error) {
				s.Require().NoError(err)
				s.Equal([]string{"/api/agent"}, paths)
			},
		},
		{
			name: "Discover uses the transport",
			run: func(o *orchestrator.Orchestrator) error {
				agents, err := o.Discover(context.Background())
				s.Require().Len(agents, 1)
				s.Equal("web-01", agents[0].Hostname)

				return err
			},
			validateFunc: func(paths []string, err error) {
				s.Require().NoError(err)
				s.Equal([]string{"/api/agent"}, paths)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var paths []string

			o := orchestrator.New("http://controller.example.com", "test-token",
				orchestrator.WithClientOptions(osapi.WithHTTPTransport(
					roundTripFunc(func(r *http.Request) (*http.Response, error) {
						paths = append(paths, r.URL.Path)

						return answer(
							r,
							http.StatusOK,
							`{"items":[{"hostname":"web-01"}],"total_items":1}`,
						), nil
					}),
				)),
			)

			err := tc.run(o)
			tc.validateFunc(paths, err)
		})
	}
}

func (s *OptionsPublicTestSuite) TestWithVerbose() {
	tests := []struct {
		name         string
		opts         []orchestrator.Option
		validateFunc func(*orchestrator.Orchestrator)
	}{
		{
			name: "Creates orchestrator without verbose",
			opts: nil,
			validateFunc: func(o *orchestrator.Orchestrator) {
				s.NotNil(o)
			},
		},
		{
			name: "Creates orchestrator with verbose",
			opts: []orchestrator.Option{orchestrator.WithVerbose()},
			validateFunc: func(o *orchestrator.Orchestrator) {
				s.NotNil(o)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			server := httptest.NewServer(
				http.HandlerFunc(func(
					w http.ResponseWriter,
					_ *http.Request,
				) {
					w.WriteHeader(http.StatusOK)
				}),
			)
			defer server.Close()

			tc.validateFunc(orchestrator.New(
				server.URL,
				"test-token",
				tc.opts...,
			))
		})
	}
}

func TestOptionsPublicTestSuite(
	t *testing.T,
) {
	suite.Run(t, new(OptionsPublicTestSuite))
}
