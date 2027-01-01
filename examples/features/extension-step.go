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

// Package main shows a plan that calls a typed step of an extension. The
// extension acme.backup adds a behavior to osapi. A step function for each
// method, such as BackupCreate, sends its call on the transport of the SDK. A
// plan calls the step function as it calls a built-in step. Each host row
// decodes into the typed row.
//
// osapi extension generate writes the step function of each method in
// gen/step of an extension module. This example has no extension module, so
// it writes the call and the step function by hand. The osapi that runs the
// plan must have the extension in its build.
//
// DAG:
//
//	health-check
//	    └── create-backup (UnsafeWrite)
//
// Run with: OSAPI_TOKEN="<jwt>" go run extension-step.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"

	"github.com/osapi-io/osapi-orchestrator/pkg/orchestrator"
)

// BackupCreateInput is the input of the method Create of acme.backup.
type BackupCreateInput struct {
	Name string `json:"name"`
}

// BackupResult is the row of each host of the method Create.
type BackupResult struct {
	Hostname string `json:"hostname"`
	Status   string `json:"status"`
	Changed  bool   `json:"changed"`
	Error    string `json:"error,omitempty"`
	Path     string `json:"path"`
}

// BackupService is the typed client of acme.backup.
type BackupService struct {
	client *osapi.Client
}

// Create makes a backup on the hosts of the target. It has no optional
// parameters, so its params are struct{}.
func (s *BackupService) Create(
	ctx context.Context,
	hostname string,
	input BackupCreateInput,
	_ struct{},
) (*osapi.Response[osapi.Collection[BackupResult]], error) {
	body, err := json.Marshal(input)
	if err != nil {
		return nil, fmt.Errorf("encode input: %w", err)
	}

	path := "/api/node/" + url.PathEscape(hostname) + "/acme.backup"
	resp, err := s.client.Request(ctx, http.MethodPost, path, body)
	if err != nil {
		return nil, fmt.Errorf("create backup: %w", err)
	}

	var rows osapi.Collection[BackupResult]
	if err := json.Unmarshal(resp.Data, &rows); err != nil {
		return nil, fmt.Errorf("decode rows: %w", err)
	}

	return osapi.NewResponse(rows, resp.RawJSON()), nil
}

// BackupCreate is the typed step of the method Create. It is an UnsafeWrite,
// because each run makes a new backup.
func BackupCreate(
	o *orchestrator.Orchestrator,
	target string,
	input BackupCreateInput,
) *orchestrator.Step {
	backups := &BackupService{client: o.Client()}

	return orchestrator.HostStep(
		o,
		"create-backup",
		orchestrator.UnsafeWrite,
		target,
		input,
		backups.Create,
	)
}

func main() {
	token := os.Getenv("OSAPI_TOKEN")
	if token == "" {
		log.Fatal("OSAPI_TOKEN is required")
	}

	controller := os.Getenv("OSAPI_URL")
	if controller == "" {
		controller = "http://localhost:8080"
	}

	o := orchestrator.New(controller, token)

	health := o.HealthCheck()
	BackupCreate(o, "_all", BackupCreateInput{Name: "nightly"}).After(health)

	report, err := o.Run(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, hr := range report.HostResults("create-backup") {
		var row BackupResult
		if err := hr.Decode(&row); err != nil {
			log.Fatal(err)
		}

		fmt.Printf("  %s: %s\n", row.Hostname, row.Path)
	}
}
