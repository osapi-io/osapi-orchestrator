// Copyright (c) 2027 John Dewey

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

package acme_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/suite"

	"example.com/acme/gen/step"
	"example.com/acme/item"
	"example.com/acme/item/gen"

	"github.com/osapi-io/osapi-orchestrator/pkg/orchestrator"
)

// ExtensionPublicTestSuite runs a plan with the typed steps that osapi
// extension generate writes in gen/step, against a fake API.
type ExtensionPublicTestSuite struct {
	suite.Suite
}

// sent is the request that the fake API got.
type sent struct {
	method, path, query, body string
}

func (s *ExtensionPublicTestSuite) TestStep() {
	tests := []struct {
		name         string
		step         func(o *orchestrator.Orchestrator) *orchestrator.Step
		stepName     string
		answer       string
		validateFunc func(got sent, hosts []orchestrator.HostResult)
	}{
		{
			name: "when a plan runs the step of a list, it sends the input and the params in the query",
			step: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return step.AcmeItemList(o, "_all", item.ListInput{Kind: "disk"},
					step.AcmeItemListParams{Match: "a*", Limit: 5})
			},
			stepName: "list-acme.item",
			answer:   `{"results":[{"hostname":"web-01","status":"ok","name":"a"}]}`,
			validateFunc: func(got sent, hosts []orchestrator.HostResult) {
				s.Equal(sent{
					method: http.MethodGet,
					path:   "/api/node/_all/acme.item",
					query:  "kind=disk&limit=5&match=a%2A",
				}, got)
				s.Require().Len(hosts, 1)
				s.Equal("web-01", hosts[0].Hostname)
				var row gen.AcmeItemItem
				s.Require().NoError(hosts[0].Decode(&row))
				s.Require().NotNil(row.Name)
				s.Equal("a", *row.Name)
			},
		},
		{
			name: "when a plan runs the step of a read, the key goes in the path",
			step: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return step.AcmeItemGet(o, "web-01", item.GetInput{Name: "a"})
			},
			stepName: "get-acme.item",
			answer:   `{"results":[{"hostname":"web-01","status":"ok","name":"a"}]}`,
			validateFunc: func(got sent, hosts []orchestrator.HostResult) {
				s.Equal(sent{method: http.MethodGet, path: "/api/node/web-01/acme.item/a"}, got)
				s.Require().Len(hosts, 1)
				s.Equal("ok", hosts[0].Status)
			},
		},
		{
			name: "when a plan runs the step of a write, the rest of the input is the body",
			step: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return step.AcmeItemUpdate(o, "web-01", item.UpdateInput{Name: "a", Text: "hi"})
			},
			stepName: "update-acme.item",
			answer:   `{"results":[{"hostname":"web-01","status":"ok","changed":true}]}`,
			validateFunc: func(got sent, hosts []orchestrator.HostResult) {
				s.Equal(sent{
					method: http.MethodPut,
					path:   "/api/node/web-01/acme.item/a",
					body:   `{"text":"hi"}`,
				}, got)
				s.Require().Len(hosts, 1)
				s.True(hosts[0].Changed)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			var got sent
			api := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					body, err := io.ReadAll(r.Body)
					s.NoError(err)
					got = sent{
						method: r.Method,
						path:   r.URL.Path,
						query:  r.URL.RawQuery,
						body:   string(body),
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(tc.answer))
				}),
			)
			defer api.Close()
			o := orchestrator.New(api.URL, "token")
			tc.step(o)

			report, err := o.Run(context.Background())

			s.Require().NoError(err)
			tc.validateFunc(got, report.HostResults(tc.stepName))
		})
	}
}

func TestExtensionPublicTestSuite(t *testing.T) {
	suite.Run(t, new(ExtensionPublicTestSuite))
}
