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
	"net/http"
	"strings"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"

	"github.com/osapi-io/osapi-orchestrator/pkg/orchestrator"
)

// TestHostOps runs each op that targets hosts against a fake controller:
// the request has the op's method and the host's path, and the report
// has the host, the job, the step's name and whether the host changed.
func (s *OpsPublicTestSuite) TestHostOps() {
	tests := []struct {
		name         string
		build        func(*orchestrator.Orchestrator) *orchestrator.Step
		validateFunc func(req request, task orchestrator.TaskResult)
	}{
		{
			name:  "HostnameGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.HostnameGet("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-hostname", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "HostnameUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.HostnameUpdate("web-01", osapi.HostnameUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-hostname", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "StatusGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.StatusGet("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-status", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "UptimeGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.UptimeGet("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-uptime", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "DiskGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.DiskGet("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-disk", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "MemoryGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.MemoryGet("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-memory", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "LoadGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.LoadGet("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-load", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "OSGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.OSGet("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-os", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "DNSGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.DNSGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-dns", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "DNSUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.DNSUpdate("web-01", osapi.DNSUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-dns", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "DNSDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.DNSDelete("web-01", osapi.DNSDeleteInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-dns", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "ConnectivityPing",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ConnectivityPing("web-01", osapi.ConnectivityPingInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("ping-connectivity", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "InterfaceList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.InterfaceList("web-01", osapi.InterfaceListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-interface", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "InterfaceGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.InterfaceGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-interface", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "InterfaceCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.InterfaceCreate("web-01", osapi.InterfaceCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-interface", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "InterfaceUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.InterfaceUpdate("web-01", osapi.InterfaceUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-interface", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "InterfaceDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.InterfaceDelete("web-01", osapi.InterfaceDeleteInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-interface", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "InterfaceRouteList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.InterfaceRouteList("web-01", "", osapi.InterfaceRouteListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-interface-route", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "InterfaceRouteCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.InterfaceRouteCreate("web-01", osapi.InterfaceRouteCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-interface-route", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "InterfaceRouteUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.InterfaceRouteUpdate("web-01", osapi.InterfaceRouteUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-interface-route", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "InterfaceRouteDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.InterfaceRouteDelete("web-01", osapi.InterfaceRouteDeleteInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-interface-route", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "NodeFileGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.NodeFileGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-node-file", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "NodeFileUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.NodeFileUpdate("web-01", osapi.NodeFileUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-node-file", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "NodeFileDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.NodeFileDelete("web-01", osapi.NodeFileDeleteInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-node-file", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "DockerList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.DockerList("web-01", osapi.DockerListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-docker", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "DockerGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.DockerGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-docker", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "DockerCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.DockerCreate("web-01", osapi.DockerCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-docker", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "DockerStart",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.DockerStart("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("start-docker", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "DockerStop",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.DockerStop("web-01", osapi.DockerStopInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("stop-docker", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "DockerExec",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.DockerExec("web-01", osapi.DockerExecInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("exec-docker", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "DockerDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.DockerDelete("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-docker", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "ImagePull",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ImagePull("web-01", osapi.ImagePullInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("pull-image", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "ImageDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ImageDelete("web-01", osapi.ImageDeleteInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-image", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "ScheduleList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ScheduleList("web-01", osapi.ScheduleListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-schedule", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "ScheduleGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ScheduleGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-schedule", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "ScheduleCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ScheduleCreate("web-01", osapi.ScheduleCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-schedule", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "ScheduleUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ScheduleUpdate("web-01", osapi.ScheduleUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-schedule", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "ScheduleDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ScheduleDelete("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-schedule", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "SysctlList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.SysctlList("web-01", osapi.SysctlListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-sysctl", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "SysctlGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.SysctlGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-sysctl", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "SysctlCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.SysctlCreate("web-01", osapi.SysctlCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-sysctl", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "SysctlUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.SysctlUpdate("web-01", osapi.SysctlUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-sysctl", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "SysctlDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.SysctlDelete("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-sysctl", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "NTPGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.NTPGet("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-ntp", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "NTPCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.NTPCreate("web-01", osapi.NTPCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-ntp", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "NTPUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.NTPUpdate("web-01", osapi.NTPUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-ntp", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "NTPDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.NTPDelete("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-ntp", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "TimezoneGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.TimezoneGet("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-timezone", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "TimezoneUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.TimezoneUpdate("web-01", osapi.TimezoneUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-timezone", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "ServiceList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ServiceList("web-01", osapi.ServiceListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-service", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "ServiceGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ServiceGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-service", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "ServiceCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ServiceCreate("web-01", osapi.ServiceCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-service", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "ServiceUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ServiceUpdate("web-01", osapi.ServiceUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-service", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "ServiceDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ServiceDelete("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-service", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "ServiceStart",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ServiceStart("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("start-service", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "ServiceStop",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ServiceStop("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("stop-service", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "ServiceRestart",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ServiceRestart("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("restart-service", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "ServiceEnable",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ServiceEnable("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("enable-service", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "ServiceDisable",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ServiceDisable("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("disable-service", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "PackageList sends its params",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.PackageList("web-01", osapi.PackageListParams{Match: "nginx", Limit: 500})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Contains(req.query, "match=nginx")
				s.Contains(req.query, "limit=500")
				s.Equal("list-package", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "PackageGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.PackageGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-package", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "PackageCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.PackageCreate("web-01", osapi.PackageCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-package", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "PackageDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.PackageDelete("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-package", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "PackageUpdatesList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.PackageUpdatesList("web-01", osapi.PackageUpdatesListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-package-updates", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "PackageUpdatesUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.PackageUpdatesUpdate("web-01") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-package-updates", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "UserList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.UserList("web-01", osapi.UserListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-user", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "UserGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.UserGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-user", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "UserCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.UserCreate("web-01", osapi.UserCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-user", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "UserUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.UserUpdate("web-01", osapi.UserUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-user", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "UserDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.UserDelete("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-user", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "UserPasswordUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.UserPasswordUpdate("web-01", osapi.UserPasswordUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-user-password", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "UserSSHKeyList sends its input and its params",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.UserSSHKeyList("web-01", "alice", osapi.UserSSHKeyListParams{Limit: 5})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Contains(req.path, "/alice/")
				s.Contains(req.query, "limit=5")
				s.Equal("list-user-ssh-key", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "UserSSHKeyCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.UserSSHKeyCreate("web-01", osapi.UserSSHKeyCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-user-ssh-key", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "UserSSHKeyDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.UserSSHKeyDelete("web-01", osapi.UserSSHKeyDeleteInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-user-ssh-key", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "GroupList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.GroupList("web-01", osapi.GroupListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-group", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "GroupGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.GroupGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-group", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "GroupCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.GroupCreate("web-01", osapi.GroupCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-group", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "GroupUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.GroupUpdate("web-01", osapi.GroupUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-group", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "GroupDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.GroupDelete("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-group", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "CertificateList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.CertificateList("web-01", osapi.CertificateListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-certificate", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "CertificateGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.CertificateGet("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-certificate", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "CertificateCreate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.CertificateCreate("web-01", osapi.CertificateCreateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("create-certificate", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "CertificateUpdate",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.CertificateUpdate("web-01", osapi.CertificateUpdateInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPut, req.method)
				s.Equal("update-certificate", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name:  "CertificateDelete",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.CertificateDelete("web-01", "") },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodDelete, req.method)
				s.Equal("delete-certificate", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "ProcessList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ProcessList("web-01", osapi.ProcessListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-process", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name:  "ProcessGet",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.ProcessGet("web-01", 0) },
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("get-process", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "ProcessSignal",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ProcessSignal("web-01", osapi.ProcessSignalInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("signal-process", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "PowerReboot",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.PowerReboot("web-01", osapi.PowerRebootInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("reboot-power", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "PowerShutdown",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.PowerShutdown("web-01", osapi.PowerShutdownInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("shutdown-power", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "LogList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.LogList("web-01", osapi.LogListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-log", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "LogSourceList",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.LogSourceList("web-01", osapi.LogSourceListParams{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodGet, req.method)
				s.Equal("list-log-source", task.Name)
				s.False(task.Changed)
			},
		},
		{
			name: "CommandExec",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.CommandExec("web-01", osapi.CommandExecInput{Command: "/usr/bin/uptime"})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("run-uptime", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "CommandShell",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.CommandShell(
					"web-01",
					osapi.CommandShellInput{Command: "/bin/echo hi | wc"},
				)
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("shell-echo", task.Name)
				s.True(task.Changed)
			},
		},
		{
			name: "CommandShell with no words",
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.CommandShell("web-01", osapi.CommandShellInput{})
			},
			validateFunc: func(req request, task orchestrator.TaskResult) {
				s.Equal(http.MethodPost, req.method)
				s.Equal("shell-shell", task.Name)
				s.True(task.Changed)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			server, got := s.serve(http.StatusOK, hostRow)

			report, err := s.run(server, tc.build)
			s.Require().NoError(err)
			s.Require().Len(*got, 1)
			s.True(strings.HasPrefix((*got)[0].path, "/api/node/web-01/"))

			s.Require().Len(report.Tasks, 1)
			task := report.Tasks[0]
			s.Equal("job-1", task.JobID)
			s.Require().Len(task.HostResults, 1)
			s.Equal("web-01", task.HostResults[0].Hostname)
			s.Equal("ok", task.HostResults[0].Status)
			s.Equal(task.Changed, task.HostResults[0].Changed)
			s.Equal("web-01", task.HostResults[0].Data["hostname"])

			tc.validateFunc((*got)[0], task)
		})
	}
}

// TestHostOpRefusals covers what a host op does with an answer that is
// not a success.
func (s *OpsPublicTestSuite) TestHostOpRefusals() {
	tests := []struct {
		name         string
		status       int
		body         string
		build        func(*orchestrator.Orchestrator) *orchestrator.Step
		validateFunc func(report *orchestrator.Report, err error)
	}{
		{
			name:   "The controller refuses the call",
			status: http.StatusUnauthorized,
			body:   `{"error":"unauthorized"}`,
			build:  func(o *orchestrator.Orchestrator) *orchestrator.Step { return o.HostnameGet("web-01") },
			validateFunc: func(_ *orchestrator.Report, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "get-hostname")
			},
		},
		{
			name:   "A host fails",
			status: http.StatusOK,
			body:   `{"results":[{"hostname":"web-01","status":"failed","error":"no such unit"}],"job_id":"j"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ServiceStart("web-01", "nginx")
			},
			validateFunc: func(report *orchestrator.Report, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "no such unit")
				s.Require().Len(report.Tasks, 1)
				s.Require().Len(report.Tasks[0].HostResults, 1)
				s.Equal("no such unit", report.Tasks[0].HostResults[0].Error)
			},
		},
		{
			name:   "A read of one host that finds no item is a not_found host, not a failure",
			status: http.StatusNotFound,
			body:   `{"error":"service not found: nginx","reason":"not_found"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ServiceGet("web-01", "nginx")
			},
			validateFunc: func(report *orchestrator.Report, err error) {
				s.Require().NoError(err)
				s.Require().Len(report.Tasks, 1)
				s.Require().Len(report.Tasks[0].HostResults, 1)
				hr := report.Tasks[0].HostResults[0]
				s.Equal("web-01", hr.Hostname)
				s.Equal(orchestrator.HostStatusNotFound, hr.Status)
				s.Equal("service not found: nginx", hr.Error)
			},
		},
		{
			name:   "A list of one host that finds no item is a not_found host",
			status: http.StatusNotFound,
			body:   `{"error":"sysctl entry not found","reason":"not_found"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.SysctlList("web-01", osapi.SysctlListParams{})
			},
			validateFunc: func(report *orchestrator.Report, err error) {
				s.Require().NoError(err)
				s.Require().Len(report.Tasks[0].HostResults, 1)
				s.Equal(orchestrator.HostStatusNotFound, report.Tasks[0].HostResults[0].Status)
			},
		},
		{
			name:   "A write of one host on an item that is not there fails",
			status: http.StatusNotFound,
			body:   `{"error":"service not found: nginx","reason":"not_found"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ServiceStart("web-01", "nginx")
			},
			validateFunc: func(_ *orchestrator.Report, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "start-service")
				s.Contains(err.Error(), "service not found: nginx")
			},
		},
		{
			name:   "An action of one host on an item that is not there fails",
			status: http.StatusNotFound,
			body:   `{"error":"process not found: 4242","reason":"not_found"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ProcessSignal("web-01", osapi.ProcessSignalInput{Signal: "TERM"})
			},
			validateFunc: func(_ *orchestrator.Report, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "signal-process")
			},
		},
		{
			name:   "A read with a 404 of another reason fails",
			status: http.StatusNotFound,
			body:   `{"error":"service is not managed: nginx","reason":"not_managed"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ServiceGet("web-01", "nginx")
			},
			validateFunc: func(_ *orchestrator.Report, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "get-service")
				s.Contains(err.Error(), "service is not managed: nginx")
			},
		},
		{
			name:   "A read with a 404 of no reason fails",
			status: http.StatusNotFound,
			body:   `{"error":"no route"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ServiceGet("web-01", "nginx")
			},
			validateFunc: func(_ *orchestrator.Report, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "get-service")
			},
		},
		{
			name:   "A broadcast read with a not_found row is no failure",
			status: http.StatusOK,
			body: `{"results":[{"hostname":"web-01","status":"ok"},` +
				`{"hostname":"web-02","status":"not_found","error":"service not found: nginx"}],"job_id":"j"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.ServiceGet("_all", "nginx")
			},
			validateFunc: func(report *orchestrator.Report, err error) {
				s.Require().NoError(err)
				s.Require().Len(report.Tasks[0].HostResults, 2)
				s.Equal(orchestrator.HostStatusNotFound, report.Tasks[0].HostResults[1].Status)
			},
		},
		{
			name:   "A command exits non-zero",
			status: http.StatusOK,
			body:   `{"results":[{"hostname":"web-01","status":"ok","exit_code":3}],"job_id":"j"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.CommandExec("web-01", osapi.CommandExecInput{Command: "false"})
			},
			validateFunc: func(report *orchestrator.Report, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "exit code 3")
				s.Require().Len(report.Tasks, 1)
				s.Require().Len(report.Tasks[0].HostResults, 1)
				s.Equal("exit code 3", report.Tasks[0].HostResults[0].Error)
			},
		},
		{
			name:   "A command's error takes precedence over its exit code",
			status: http.StatusOK,
			body:   `{"results":[{"hostname":"web-01","status":"failed","exit_code":3,"error":"timed out"}],"job_id":"j"}`,
			build: func(o *orchestrator.Orchestrator) *orchestrator.Step {
				return o.CommandShell("web-01", osapi.CommandShellInput{Command: "sleep 9"})
			},
			validateFunc: func(report *orchestrator.Report, err error) {
				s.Require().Error(err)
				s.Contains(err.Error(), "timed out")
				s.Require().Len(report.Tasks, 1)
				s.Require().Len(report.Tasks[0].HostResults, 1)
				s.Equal("timed out", report.Tasks[0].HostResults[0].Error)
			},
		},
	}

	for _, tc := range tests {
		s.Run(tc.name, func() {
			server, _ := s.serve(tc.status, tc.body)

			report, err := s.run(server, tc.build)
			tc.validateFunc(report, err)
		})
	}
}
