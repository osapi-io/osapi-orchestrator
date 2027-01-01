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
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"
	"github.com/stretchr/testify/suite"

	"github.com/osapi-io/osapi-orchestrator/pkg/orchestrator"
)

// hostRow is the answer of the fake controller for a host op: one host
// that changed, and a job.
const hostRow = `{"results":[{"hostname":"web-01","status":"ok","changed":true}],"job_id":"job-1"}`

type OpsPublicTestSuite struct {
	suite.Suite
}

// request is what the fake controller received.
type request struct {
	method string
	path   string
	query  string
	body   string
}

// serve starts a fake controller that answers each request with status
// and body, and records the requests. A lock guards got, because steps
// that run in parallel send their requests at the same time.
func (s *OpsPublicTestSuite) serve(
	status int,
	body string,
) (*httptest.Server, *[]request) {
	var (
		mu  sync.Mutex
		got []request
	)

	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		b, err := io.ReadAll(r.Body)
		s.NoError(err)
		mu.Lock()
		got = append(got, request{
			method: r.Method,
			path:   r.URL.Path,
			query:  r.URL.RawQuery,
			body:   string(b),
		})
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	s.T().Cleanup(server.Close)

	return server, &got
}

// run builds one step on an orchestrator that talks to server, and runs
// the plan.
func (s *OpsPublicTestSuite) run(
	server *httptest.Server,
	build func(*orchestrator.Orchestrator) *orchestrator.Step,
) (*orchestrator.Report, error) {
	o := orchestrator.New(server.URL, "test-token")
	build(o)

	return o.Run(context.Background())
}

// TestControllerOps runs the ops that call the controller itself: health,
// the Object Store and the agents.
func (s *OpsPublicTestSuite) TestControllerOps() {
	tests := []struct {
		name         string
		status       int
		body         string
		build        func(*orchestrator.Orchestrator) *orchestrator.Step
		validateFunc func(report *orchestrator.Report, got []request, err error)
	}{
		{
			name:   "HealthCheck",
			status: http.StatusOK,
			body:   `{"status":"ok"}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.HealthCheck() },
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Equal(http.MethodGet, got[len(got)-1].method)
				s.Equal("/api/health", got[len(got)-1].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("health-check", report.Tasks[0].Name)
				s.False(report.Tasks[0].Changed)
			},
		},
		{
			name:   "HealthCheck refused",
			status: http.StatusServiceUnavailable,
			body:   `{"error":"down"}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.HealthCheck() },
			validateFunc: func(_ *orchestrator.Report, _ []request, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "health check")
			},
		},
		{
			name:   "FileUpload with force replaces the object",
			status: http.StatusOK,
			body:   `{"name":"app.conf","changed":true}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.FileUpload("app.conf", "raw", []byte("x"), orchestrator.WithForce())
			},
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Equal(http.MethodPut, got[len(got)-1].method)
				s.Equal("/api/file/app.conf", got[len(got)-1].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("upload-file", report.Tasks[0].Name)
				s.True(report.Tasks[0].Changed)
				raw, err := json.Marshal(report.Tasks[0].Data)
				s.Require().NoError(err)
				s.Contains(string(raw), "app.conf")
			},
		},
		{
			name:   "FileUpload with force of a name that is not stored falls back to a POST",
			status: http.StatusNotFound,
			body:   `{"error":"file not found"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.FileUpload("app.conf", "raw", []byte("x"), orchestrator.WithForce())
			},
			validateFunc: func(_ *orchestrator.Report, got []request, err error) {
				s.Require().Error(err)
				s.Require().Len(got, 2)
				s.Equal(http.MethodPut, got[0].method)
				s.Equal(http.MethodPost, got[1].method)
				s.Equal("/api/file/app.conf", got[1].path)
			},
		},
		{
			name:   "FileUpload of a name that the controller does not find does not try again",
			status: http.StatusNotFound,
			body:   `{"error":"file not found"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.FileUpload("app.conf", "raw", []byte("x"))
			},
			validateFunc: func(_ *orchestrator.Report, got []request, err error) {
				s.Require().Error(err)
				s.Require().Len(got, 1)
				s.Equal(http.MethodPost, got[0].method)
			},
		},
		{
			name:   "FileUpload refused",
			status: http.StatusForbidden,
			body:   `{"error":"forbidden"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.FileUpload("app.conf", "raw", []byte("x"), orchestrator.WithForce())
			},
			validateFunc: func(_ *orchestrator.Report, _ []request, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "upload file app.conf")
			},
		},
		{
			name:   "FileChanged",
			status: http.StatusOK,
			body:   `{"name":"app.conf","changed":true}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.FileChanged("app.conf", []byte("x"))
			},
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Equal(http.MethodGet, got[len(got)-1].method)
				s.Equal("/api/file/app.conf", got[len(got)-1].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("check-file", report.Tasks[0].Name)
				s.True(report.Tasks[0].Changed)
				raw, err := json.Marshal(report.Tasks[0].Data)
				s.Require().NoError(err)
				s.Contains(string(raw), "app.conf")
			},
		},
		{
			name:   "FileChanged refused",
			status: http.StatusForbidden,
			body:   `{"error":"forbidden"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.FileChanged("app.conf", []byte("x"))
			},
			validateFunc: func(_ *orchestrator.Report, _ []request, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "check file app.conf")
			},
		},
		{
			name:   "AgentList",
			status: http.StatusOK,
			body:   `{"items":[{"hostname":"web-01"}],"total_items":1}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.AgentList() },
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Equal(http.MethodGet, got[len(got)-1].method)
				s.Equal("/api/agent", got[len(got)-1].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("list-agents", report.Tasks[0].Name)
				s.False(report.Tasks[0].Changed)
			},
		},
		{
			name:   "AgentList refused",
			status: http.StatusForbidden,
			body:   `{"error":"forbidden"}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.AgentList() },
			validateFunc: func(_ *orchestrator.Report, _ []request, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "list agents")
			},
		},
		{
			name:   "AgentGet",
			status: http.StatusOK,
			body:   `{"hostname":"web-01"}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.AgentGet("web-01") },
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Equal(http.MethodGet, got[len(got)-1].method)
				s.Equal("/api/agent/web-01", got[len(got)-1].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("get-agent", report.Tasks[0].Name)
				s.False(report.Tasks[0].Changed)
				raw, err := json.Marshal(report.Tasks[0].Data)
				s.Require().NoError(err)
				s.Contains(string(raw), "web-01")
			},
		},
		{
			name:   "AgentGet refused",
			status: http.StatusNotFound,
			body:   `{"error":"no agent"}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.AgentGet("web-01") },
			validateFunc: func(_ *orchestrator.Report, _ []request, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "get agent web-01")
			},
		},
		{
			name:   "AgentDrain",
			status: http.StatusNoContent,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.AgentDrain("web-01") },
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Equal(http.MethodPost, got[len(got)-1].method)
				s.Equal("/api/agent/web-01/drain", got[len(got)-1].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("drain-agent", report.Tasks[0].Name)
				s.True(report.Tasks[0].Changed)
			},
		},
		{
			name:   "AgentDrain of an agent that already drains",
			status: http.StatusConflict,
			body:   `{"error":"Agent already in requested state."}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.AgentDrain("web-01") },
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Equal(http.MethodPost, got[len(got)-1].method)
				s.Equal("/api/agent/web-01/drain", got[len(got)-1].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("drain-agent", report.Tasks[0].Name)
				s.False(report.Tasks[0].Changed)
			},
		},
		{
			name:   "AgentUndrain",
			status: http.StatusNoContent,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.AgentUndrain("web-01") },
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Equal(http.MethodPost, got[len(got)-1].method)
				s.Equal("/api/agent/web-01/undrain", got[len(got)-1].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("undrain-agent", report.Tasks[0].Name)
				s.True(report.Tasks[0].Changed)
			},
		},
		{
			name:   "AgentUndrain of an agent that takes jobs",
			status: http.StatusConflict,
			body:   `{"error":"Agent not in draining or cordoned state."}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.AgentUndrain("web-01") },
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Equal(http.MethodPost, got[len(got)-1].method)
				s.Equal("/api/agent/web-01/undrain", got[len(got)-1].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("undrain-agent", report.Tasks[0].Name)
				s.False(report.Tasks[0].Changed)
			},
		},
		{
			name:   "AgentDrain refused",
			status: http.StatusNotFound,
			body:   `{"error":"no agent"}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.AgentDrain("web-01") },
			validateFunc: func(_ *orchestrator.Report, _ []request, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "drain-agent web-01")
			},
		},
		{
			name:   "FileUpload of the content already stored changes nothing",
			status: http.StatusOK,
			body:   `{"name":"app.conf","sha256":"` + sumOfX + `"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.FileUpload("app.conf", "raw", []byte("x"))
			},
			validateFunc: func(report *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Require().Len(got, 1)
				s.Equal(http.MethodPost, got[0].method)
				s.Equal("/api/file/app.conf", got[0].path)
				s.Require().Len(report.Tasks, 1)
				s.Equal("upload-file", report.Tasks[0].Name)
				s.False(report.Tasks[0].Changed)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			server, got := s.serve(tc.status, tc.body)

			report, err := s.run(server, tc.build)
			tc.validateFunc(report, *got, err)
		})
	}
}

// backupInput and backupRow are the input and the row of a method of an
// extension, acme.backup.
type backupInput struct {
	Name string `json:"name"`
}

type backupRow struct {
	Hostname string `json:"hostname"`
	Status   string `json:"status"`
	Changed  bool   `json:"changed"`
	Error    string `json:"error,omitempty"`
	Size     int    `json:"size"`
}

// backups is the typed client of the extension acme.backup, on the
// transport of the SDK, as an extension module has it.
type backups struct {
	c *osapi.Client
}

// Create is the method of acme.backup that makes a backup on the hosts.
// It has no optional parameters, so its params are struct{}.
func (b backups) Create(
	ctx context.Context,
	hostname string,
	input backupInput,
	_ struct{},
) (*osapi.Response[osapi.Collection[backupRow]], error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode input: %w", err)
	}

	resp, err := b.c.Request(ctx, http.MethodPost, "/api/node/"+hostname+"/acme.backup", body)
	if err != nil {
		return nil, fmt.Errorf("create backup: %w", err)
	}

	var col osapi.Collection[backupRow]
	if err := json.Unmarshal(resp.Data, &col); err != nil {
		return nil, fmt.Errorf("decode rows: %w", err)
	}

	return osapi.NewResponse(col, resp.RawJSON()), nil
}

// TestHostStep runs a host step of an extension's typed client against a
// fake controller.
func (s *OpsPublicTestSuite) TestHostStep() {
	createBackup := func(
		o *orchestrator.Orchestrator,
		kind orchestrator.StepKind,
		target string,
	) *orchestrator.Step {
		call := backups{c: o.Client()}.Create
		input := backupInput{Name: "nightly"}

		return orchestrator.HostStep(o, "create-backup", kind, target, input, call)
	}

	tests := []struct {
		name         string
		status       int
		body         string
		build        func(*orchestrator.Orchestrator) *orchestrator.Step
		validateFunc func(report *orchestrator.Report, got []request, err error)
	}{
		{
			name:   "sends the typed input to the hosts of the target",
			status: http.StatusOK,
			body:   hostRow,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return createBackup(o, orchestrator.Write, "_all")
			},
			validateFunc: func(_ *orchestrator.Report, got []request, err error) {
				s.Require().NoError(err)
				s.Require().Len(got, 1)
				s.Equal(http.MethodPost, got[0].method)
				s.Equal("/api/node/_all/acme.backup", got[0].path)
				s.JSONEq(`{"name":"nightly"}`, got[0].body)
			},
		},
		{
			name:   "gives a host result for each row, which decodes into the row type",
			status: http.StatusOK,
			body: `{"results":[` +
				`{"hostname":"web-01","status":"ok","changed":true,"size":42},` +
				`{"hostname":"web-02","status":"ok","changed":false,"size":7}` +
				`],"job_id":"job-1"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return createBackup(o, orchestrator.Write, "_all")
			},
			validateFunc: func(report *orchestrator.Report, _ []request, err error) {
				s.Require().NoError(err)
				s.Require().Len(report.Tasks, 1)
				task := report.Tasks[0]
				s.Equal("create-backup", task.Name)
				s.Equal("job-1", task.JobID)
				s.True(task.Changed)
				s.Require().Len(task.HostResults, 2)

				var row backupRow
				s.Require().NoError(task.HostResults[1].Decode(&row))
				s.Equal(backupRow{Hostname: "web-02", Status: "ok", Size: 7}, row)
			},
		},
		{
			name:   "names a second step of the same name name-2",
			status: http.StatusOK,
			body:   hostRow,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				createBackup(o, orchestrator.Write, "web-01")

				return createBackup(o, orchestrator.Write, "web-02")
			},
			validateFunc: func(report *orchestrator.Report, _ []request, err error) {
				s.Require().NoError(err)
				s.Require().Len(report.Tasks, 2)
				s.ElementsMatch(
					[]string{"create-backup", "create-backup-2"},
					[]string{report.Tasks[0].Name, report.Tasks[1].Name},
				)
			},
		},
		{
			name:   "fails the step when a host fails",
			status: http.StatusOK,
			body:   `{"results":[{"hostname":"web-01","status":"failed","error":"disk full"}],"job_id":"j"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return createBackup(o, orchestrator.Write, "web-01")
			},
			validateFunc: func(report *orchestrator.Report, _ []request, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "disk full")
				s.Require().Len(report.Tasks, 1)
				s.Require().Len(report.Tasks[0].HostResults, 1)
				s.Equal("disk full", report.Tasks[0].HostResults[0].Error)
			},
		},
		{
			name:   "fails the step with its name when the controller refuses the call",
			status: http.StatusUnauthorized,
			body:   `{"error":"unauthorized"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return createBackup(o, orchestrator.Write, "web-01")
			},
			validateFunc: func(_ *orchestrator.Report, _ []request, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "create-backup")
			},
		},
		{
			name:   "a read of one host that finds no item is a not_found host",
			status: http.StatusNotFound,
			body:   `{"error":"backup not found: nightly","reason":"not_found"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return createBackup(o, orchestrator.Read, "web-01")
			},
			validateFunc: func(report *orchestrator.Report, _ []request, err error) {
				s.Require().NoError(err)
				s.Require().Len(report.Tasks, 1)
				s.Require().Len(report.Tasks[0].HostResults, 1)
				hr := report.Tasks[0].HostResults[0]
				s.Equal("web-01", hr.Hostname)
				s.Equal(orchestrator.HostStatusNotFound, hr.Status)
				s.Equal("backup not found: nightly", hr.Error)
			},
		},
		{
			name:   "a write of one host on an item that is not there fails",
			status: http.StatusNotFound,
			body:   `{"error":"backup not found: nightly","reason":"not_found"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return createBackup(o, orchestrator.Write, "web-01")
			},
			validateFunc: func(_ *orchestrator.Report, _ []request, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "create-backup")
				s.Contains(err.Error(), "backup not found: nightly")
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			server, got := s.serve(tc.status, tc.body)

			report, err := s.run(server, tc.build)
			tc.validateFunc(report, *got, err)
		})
	}
}

func TestOpsPublicTestSuite(t *testing.T) {
	suite.Run(t, new(OpsPublicTestSuite))
}

// sumOfX is the SHA-256 of "x".
const sumOfX = "2d711642b726b04401627ca9fbac32f5c8530fb1903cc4db02258717921a4881"
