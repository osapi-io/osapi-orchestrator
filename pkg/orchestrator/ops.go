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
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"
	"github.com/osapi-io/osapi/pkg/sdk/types"

	"github.com/osapi-io/osapi-orchestrator/internal/engine"
)

// HostCall is an SDK call on the hosts of a target, with the input In and
// the optional parameters P. It answers with one row of Out for each host.
// A method of a service of the SDK, such as c.Hostname.Update, is a
// HostCall, and so is a method of the typed client of an extension.
type HostCall[In, P, Out any] func(
	ctx context.Context,
	target string,
	input In,
	params P,
) (*osapi.Response[osapi.Collection[Out]], error)

// StepKind is what a host step does on its hosts. It tells how the step
// treats a 404, and if a retry can run the step again.
type StepKind int

const (
	// Read is a get or a list. A 404 of the reason not_found from one host
	// is a host result of the status not_found, not a failure.
	Read StepKind = iota
	// Write is an idempotent write. A retry can run it again.
	Write
	// UnsafeWrite is a write that is not idempotent, such as a reboot. A
	// retry runs it again only when the step has RetryUnsafe.
	UnsafeWrite
)

// HostStep creates a step that runs call on the hosts of target, with
// input. The step is named name, then name-2, as a built-in step is. kind
// tells if the step reads or writes. The step has a host result for each
// row of Out, and Decode reads a row into Out. The call gets the zero value
// of P, so that it waits for the rows of its hosts.
func HostStep[In, P, Out any](
	o *Orchestrator,
	name string,
	kind StepKind,
	target string,
	input In,
	call HostCall[In, P, Out],
) *Step {
	return rowStep(o, name, kind, target, input, call, hostResultOf[Out])
}

// noInput is the HostCall of an SDK call that takes no input, such as
// c.Hostname.Get.
func noInput[P, Out any](
	call func(ctx context.Context, target string, params P) (*osapi.Response[osapi.Collection[Out]], error),
) HostCall[struct{}, P, Out] {
	return func(
		ctx context.Context,
		target string,
		_ struct{},
		params P,
	) (*osapi.Response[osapi.Collection[Out]], error) {
		return call(ctx, target, params)
	}
}

// paramsInput is the HostCall of an SDK call whose only input is its
// params, such as c.Docker.List: the params of the step are its input.
func paramsInput[P, Out any](
	call func(ctx context.Context, target string, params P) (*osapi.Response[osapi.Collection[Out]], error),
) HostCall[P, struct{}, Out] {
	return func(
		ctx context.Context,
		target string,
		params P,
		_ struct{},
	) (*osapi.Response[osapi.Collection[Out]], error) {
		return call(ctx, target, params)
	}
}

// withParams is the HostCall of call with params, for an SDK call that
// takes an input and params, such as c.UserSSHKey.List.
func withParams[In, P, Out any](
	call HostCall[In, P, Out],
	params P,
) HostCall[In, struct{}, Out] {
	return func(
		ctx context.Context,
		target string,
		input In,
		_ struct{},
	) (*osapi.Response[osapi.Collection[Out]], error) {
		return call(ctx, target, input, params)
	}
}

// rowStep is HostStep with the mapping of a row to a host result.
// A read of one host that the API answers with a 404 of the reason
// not_found found no item there: it is one host result of the status
// not_found, which is no failure, as a not_found row of a broadcast is.
// A write keeps that 404 as its error, because it did not make the change.
func rowStep[In, P, Out any](
	o *Orchestrator,
	name string,
	kind StepKind,
	target string,
	input In,
	call HostCall[In, P, Out],
	toHost func(Out) (engine.HostResult, error),
) *Step {
	task := o.plan.TaskFunc(
		o.nextOpName(name),
		func(
			ctx context.Context,
			_ *osapi.Client,
		) (*engine.Result, error) {
			var params P
			resp, err := call(ctx, target, input, params)
			var notFound *osapi.NotFoundError
			if kind == Read && errors.As(err, &notFound) &&
				notFound.Reason == types.ReasonNotFound {
				return &engine.Result{HostResults: []engine.HostResult{{
					Hostname: target,
					Status:   HostStatusNotFound,
					Error:    notFound.Message,
				}}}, nil
			}
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}

			return engine.CollectionResult(resp.Data, resp.RawJSON(), toHost)
		},
	)

	if kind == UnsafeWrite {
		task.SetUnsafe()
	}

	return &Step{task: task}
}

// hostResultOf reads the hostname, status, changed and error fields
// that each row of the SDK has, through its JSON.
func hostResultOf[T any](
	r T,
) (engine.HostResult, error) {
	data, err := engine.StructToMap(r)
	if err != nil {
		return engine.HostResult{}, err
	}

	hr := engine.HostResult{Data: data}
	hr.Hostname, _ = data["hostname"].(string)
	hr.Status, _ = data["status"].(string)
	hr.Changed, _ = data["changed"].(bool)
	hr.Error, _ = data["error"].(string)

	return hr, nil
}

// dataResult is a Result with changed and the fields of v as its data,
// for a step that does not run on hosts.
func dataResult(
	changed bool,
	v any,
) (*engine.Result, error) {
	data, err := engine.StructToMap(v)
	if err != nil {
		return nil, fmt.Errorf("result data: %w", err)
	}

	return &engine.Result{Changed: changed, Data: data}, nil
}

// commandHostResult is hostResultOf for a command, where a non-zero exit
// code is a failure, so that guards like OnlyIfAnyHostFailed work for
// command steps. An error from the server takes precedence.
func commandHostResult(
	r osapi.CommandResult,
) (engine.HostResult, error) {
	hr, err := hostResultOf(r)
	if err == nil && hr.Error == "" && r.ExitCode != 0 {
		hr.Error = fmt.Sprintf("exit code %d", r.ExitCode)
	}

	return hr, err
}

// ---------------------------------------------------------------------------
// Health
// ---------------------------------------------------------------------------

// HealthCheck creates a step that checks the controller is alive.
func (o *Orchestrator) HealthCheck() *Step {
	name := o.nextOpName("health-check")

	task := o.plan.TaskFunc(
		name,
		func(
			ctx context.Context,
			c *osapi.Client,
		) (*engine.Result, error) {
			if _, err := c.Health.Liveness(ctx); err != nil {
				return nil, fmt.Errorf("health check: %w", err)
			}

			return &engine.Result{Changed: false}, nil
		},
	)

	return &Step{task: task}
}

// ---------------------------------------------------------------------------
// Command
// ---------------------------------------------------------------------------

// CommandExec creates a step that runs Command.Exec on the target: run a
// command with its arguments. The step is named after the command. A
// non-zero exit code fails the host.
func (o *Orchestrator) CommandExec(
	target string,
	input osapi.CommandExecInput,
) *Step {
	return rowStep(
		o, "run-"+filepath.Base(input.Command), UnsafeWrite, target, input,
		o.Client().Command.Exec, commandHostResult,
	)
}

// CommandShell creates a step that runs Command.Shell on the target: run a
// command line in a shell. The step is named after the first word of the
// line. A non-zero exit code fails the host.
func (o *Orchestrator) CommandShell(
	target string,
	input osapi.CommandShellInput,
) *Step {
	first := "shell"
	if words := strings.Fields(input.Command); len(words) > 0 {
		first = filepath.Base(words[0])
	}

	return rowStep(
		o, "shell-"+first, UnsafeWrite, target, input,
		o.Client().Command.Shell, commandHostResult,
	)
}

// ---------------------------------------------------------------------------
// File (Object Store)
// ---------------------------------------------------------------------------

// FileUpload creates a step that uploads data to the Object Store. The
// upload is idempotent: the SDK sends the SHA-256 of data, and the
// controller skips it when the content is unchanged. Other content under
// name is a conflict. Pass WithForce to replace the object always.
func (o *Orchestrator) FileUpload(
	name string,
	contentType types.ContentType,
	data []byte,
	opts ...UploadOption,
) *Step {
	cfg := &uploadConfig{}
	for _, opt := range opts {
		opt(cfg)
	}

	task := o.plan.TaskFunc(
		o.nextOpName("upload-file"),
		func(
			ctx context.Context,
			c *osapi.Client,
		) (*engine.Result, error) {
			upload := c.File.Upload
			if cfg.force {
				upload = c.File.Update
			}

			resp, err := upload(ctx, name, contentType, bytes.NewReader(data))
			var notFound *osapi.NotFoundError
			if cfg.force && errors.As(err, &notFound) {
				// Update replaces a stored file only: Upload creates a new one.
				resp, err = c.File.Upload(ctx, name, contentType, bytes.NewReader(data))
			}
			if err != nil {
				return nil, fmt.Errorf("upload file %s: %w", name, err)
			}

			return dataResult(resp.Data.Changed, resp.Data)
		},
	)

	return &Step{task: task}
}

// FileChanged creates a step that checks whether data differs from the
// object stored under name. It pairs with OnlyIfChanged to skip an
// upload when the content is unchanged.
func (o *Orchestrator) FileChanged(
	name string,
	data []byte,
) *Step {
	task := o.plan.TaskFunc(
		o.nextOpName("check-file"),
		func(
			ctx context.Context,
			c *osapi.Client,
		) (*engine.Result, error) {
			resp, err := c.File.GetChanged(ctx, name, bytes.NewReader(data))
			if err != nil {
				return nil, fmt.Errorf("check file %s: %w", name, err)
			}

			return dataResult(resp.Data.Changed, resp.Data)
		},
	)

	return &Step{task: task}
}

// ---------------------------------------------------------------------------
// Agent
// ---------------------------------------------------------------------------

// AgentList creates a step that lists the agents.
func (o *Orchestrator) AgentList() *Step {
	task := o.plan.TaskFunc(
		o.nextOpName("list-agents"),
		func(
			ctx context.Context,
			c *osapi.Client,
		) (*engine.Result, error) {
			resp, err := c.Agent.List(ctx, osapi.AgentListParams{})
			if err != nil {
				return nil, fmt.Errorf("list agents: %w", err)
			}

			return dataResult(false, resp.Data)
		},
	)

	return &Step{task: task}
}

// AgentGet creates a step that gets one agent.
func (o *Orchestrator) AgentGet(
	hostname string,
) *Step {
	task := o.plan.TaskFunc(
		o.nextOpName("get-agent"),
		func(
			ctx context.Context,
			c *osapi.Client,
		) (*engine.Result, error) {
			resp, err := c.Agent.Get(ctx, hostname)
			if err != nil {
				return nil, fmt.Errorf("get agent %s: %w", hostname, err)
			}

			return dataResult(false, resp.Data)
		},
	)

	return &Step{task: task}
}

// AgentDrain creates a step that drains an agent, so that it takes no
// new jobs. The step is changed when the agent was not draining. An
// agent that already drains, which osapi answers with 409, is
// unchanged, so that a retry and a second run succeed.
func (o *Orchestrator) AgentDrain(
	hostname string,
) *Step {
	return o.agentAction("drain-agent", hostname, func(
		ctx context.Context,
		c *osapi.Client,
	) error {
		return c.Agent.Drain(ctx, hostname)
	})
}

// AgentUndrain creates a step that undrains an agent, so that it takes
// jobs again. The step is changed when the agent was draining or
// cordoned. An agent that takes jobs already, which osapi answers with
// 409, is unchanged.
func (o *Orchestrator) AgentUndrain(
	hostname string,
) *Step {
	return o.agentAction("undrain-agent", hostname, func(
		ctx context.Context,
		c *osapi.Client,
	) error {
		return c.Agent.Undrain(ctx, hostname)
	})
}

// agentAction makes the step of an agent call that answers with no data.
// A success changed the agent's state. A 409 says that the agent is
// already in that state, so the step is unchanged, not failed.
func (o *Orchestrator) agentAction(
	prefix string,
	hostname string,
	call func(ctx context.Context, c *osapi.Client) error,
) *Step {
	task := o.plan.TaskFunc(
		o.nextOpName(prefix),
		func(
			ctx context.Context,
			c *osapi.Client,
		) (*engine.Result, error) {
			err := call(ctx, c)

			var conflict *osapi.ConflictError
			if errors.As(err, &conflict) {
				return &engine.Result{Changed: false}, nil
			}

			if err != nil {
				return nil, fmt.Errorf("%s %s: %w", prefix, hostname, err)
			}

			return &engine.Result{Changed: true}, nil
		},
	)

	return &Step{task: task}
}
