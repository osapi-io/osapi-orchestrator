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
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"
	"github.com/stretchr/testify/suite"
)

type DiscoverTestSuite struct {
	suite.Suite
}

func (s *DiscoverTestSuite) TestFactValue() {
	tests := []struct {
		name         string
		agent        osapi.AgentInfo
		key          string
		validateFunc func(got string)
	}{
		{
			name: "os.distribution with OSInfo returns Distribution",
			agent: osapi.AgentInfo{
				OSInfo: osapi.OSInfoResponse{
					Distribution: "Ubuntu",
					Version:      "22.04",
				},
			},
			key: "os.distribution",
			validateFunc: func(got string) {
				s.Equal("Ubuntu", got)
			},
		},
		{
			name: "os.version with OSInfo returns Version",
			agent: osapi.AgentInfo{
				OSInfo: osapi.OSInfoResponse{
					Distribution: "Ubuntu",
					Version:      "22.04",
				},
			},
			key: "os.version",
			validateFunc: func(got string) {
				s.Equal("22.04", got)
			},
		},
		{
			name: "architecture returns Architecture",
			agent: osapi.AgentInfo{
				Architecture: "amd64",
			},
			key: "architecture",
			validateFunc: func(got string) {
				s.Equal("amd64", got)
			},
		},
		{
			name: "service_manager returns ServiceMgr",
			agent: osapi.AgentInfo{
				ServiceMgr: "systemd",
			},
			key: "service_manager",
			validateFunc: func(got string) {
				s.Equal("systemd", got)
			},
		},
		{
			name: "package_manager returns PackageMgr",
			agent: osapi.AgentInfo{
				PackageMgr: "apt",
			},
			key: "package_manager",
			validateFunc: func(got string) {
				s.Equal("apt", got)
			},
		},
		{
			name: "kernel_version returns KernelVersion",
			agent: osapi.AgentInfo{
				KernelVersion: "5.15.0",
			},
			key: "kernel_version",
			validateFunc: func(got string) {
				s.Equal("5.15.0", got)
			},
		},
		{
			name: "Falls back to Facts map for unknown keys",
			agent: osapi.AgentInfo{
				Facts: map[string]any{
					"datacenter": "us-east-1",
				},
			},
			key: "datacenter",
			validateFunc: func(got string) {
				s.Equal("us-east-1", got)
			},
		},
		{
			name:  "Returns empty for nil OSInfo on os.distribution",
			agent: osapi.AgentInfo{},
			key:   "os.distribution",
			validateFunc: func(got string) {
				s.Equal("", got)
			},
		},
		{
			name:  "Returns empty for nil OSInfo on os.version",
			agent: osapi.AgentInfo{},
			key:   "os.version",
			validateFunc: func(got string) {
				s.Equal("", got)
			},
		},
		{
			name:  "Returns empty for missing fact",
			agent: osapi.AgentInfo{},
			key:   "nonexistent",
			validateFunc: func(got string) {
				s.Equal("", got)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			tc.validateFunc(factValue(tc.agent, tc.key))
		})
	}
}

func (s *DiscoverTestSuite) TestFetchAgents() {
	tests := []struct {
		name         string
		handler      http.HandlerFunc
		setup        func()
		teardown     func()
		validateFunc func([]osapi.AgentInfo, error)
	}{
		{
			name: "returns agents on success",
			handler: http.HandlerFunc(func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(
					`{"items":[{"hostname":"web-01","state": "Ready"}],"total_items":1}`,
				))
			}),
			validateFunc: func(
				agents []osapi.AgentInfo,
				err error,
			) {
				s.NoError(err)
				s.Len(agents, 1)
				s.Equal("web-01", agents[0].Hostname)
			},
		},
		{
			name: "returns error when plan fails",
			handler: http.HandlerFunc(func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"server error"}`))
			}),
			validateFunc: func(
				agents []osapi.AgentInfo,
				err error,
			) {
				s.Error(err)
				s.Nil(agents)
				s.Contains(err.Error(), "run agent list")
			},
		},
		{
			name: "returns error when decode fails",
			handler: http.HandlerFunc(func(
				w http.ResponseWriter,
				_ *http.Request,
			) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(
					`{"items":[{"hostname":"web-01"}],"total_items":1}`,
				))
			}),
			setup: func() {
				fetchAgentsDecodeName = "wrong-name"
			},
			teardown: func() {
				fetchAgentsDecodeName = "list-agents"
			},
			validateFunc: func(
				agents []osapi.AgentInfo,
				err error,
			) {
				s.Error(err)
				s.Nil(agents)
				s.Contains(err.Error(), "decode agent list")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			if tc.setup != nil {
				tc.setup()
			}
			if tc.teardown != nil {
				defer tc.teardown()
			}

			server := httptest.NewServer(tc.handler)
			defer server.Close()

			orch := New(server.URL, "test-token")
			agents, err := orch.fetchAgents(context.Background())
			tc.validateFunc(agents, err)
		})
	}
}

func TestDiscoverTestSuite(
	t *testing.T,
) {
	suite.Run(t, new(DiscoverTestSuite))
}
