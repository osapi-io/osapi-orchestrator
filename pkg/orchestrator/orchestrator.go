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

// Package orchestrator provides a declarative DSL for OSAPI infrastructure
// operations. Users declare what operations to run, where, in what order,
// and under what conditions. The orchestrator handles DAG execution,
// parallelism, retries, and reporting.
package orchestrator

import (
	"context"
	"fmt"
	"slices"

	osapi "github.com/osapi-io/osapi/pkg/sdk/client"

	"github.com/osapi-io/osapi-orchestrator/internal/engine"
)

// New creates an Orchestrator connected to the given OSAPI server.
func New(
	url string,
	token string,
	opts ...Option,
) *Orchestrator {
	cfg := &config{}
	for _, o := range opts {
		o(cfg)
	}

	client := osapi.New(url, token, cfg.clientOpts...)
	r := newLipglossRenderer()
	r.verbose = cfg.verbose
	planOpts := []engine.PlanOption{engine.WithHooks(rendererHooks(r))}
	if cfg.strategy != nil {
		planOpts = append(planOpts, engine.OnError(toSDKStrategy(*cfg.strategy)))
	}

	if cfg.retry != nil {
		planOpts = append(
			planOpts,
			engine.WithRetry(enginePolicy(cfg.retry.count, cfg.retry.opts)),
		)
	}

	plan := engine.NewPlan(client, planOpts...)

	return &Orchestrator{
		plan:      plan,
		nameCount: make(map[string]int),
		renderer:  r,
	}
}

// Client returns the client of osapi that each step of the plan uses. The
// call of a step of an extension sends its request with it, as the HostCall
// of a HostStep.
func (o *Orchestrator) Client() *osapi.Client {
	return o.plan.Client()
}

// Run executes the plan and returns a report. When a step fails, Run
// returns the report with the error: the report has each step that
// ran, and the steps that did not run as skipped. Only a plan that is
// not valid gives no report.
func (o *Orchestrator) Run(
	ctx context.Context,
) (*Report, error) {
	sdkReport, err := o.plan.Run(ctx)
	if sdkReport == nil {
		return nil, err
	}

	return toReport(sdkReport), err
}

// TaskFunc creates a custom step that receives the OSAPI client and
// completed results from prior steps. Use this for operations not
// covered by the typed constructors, the client provides full access
// to the SDK for calling any API endpoint.
func (o *Orchestrator) TaskFunc(
	name string,
	fn func(ctx context.Context, c *osapi.Client, r Results) (*Result, error),
) *Step {
	task := o.plan.TaskFuncWithResults(
		name,
		func(
			ctx context.Context,
			c *osapi.Client,
			results engine.Results,
		) (*engine.Result, error) {
			result, err := fn(ctx, c, Results{results: results})

			return toEngineResult(result), err
		},
	)

	return &Step{task: task}
}

// rendererHooks translates SDK hook callbacks into renderer calls.
func rendererHooks(
	r renderer,
) engine.Hooks {
	levelParallel := make(map[int]bool)

	return engine.Hooks{
		BeforePlan: func(
			summary engine.PlanSummary,
		) {
			r.PlanStart(summary)
		},
		AfterPlan: func(
			report *engine.Report,
		) {
			r.PlanDone(toReport(report))
		},
		BeforeLevel: func(
			level int,
			tasks []*engine.Task,
			parallel bool,
		) {
			levelParallel[level] = parallel

			names := make([]string, len(tasks))
			for i, t := range tasks {
				names[i] = t.Name()
			}

			r.LevelStart(level, names, parallel)
		},
		AfterLevel: func(
			level int,
			results []engine.TaskResult,
		) {
			changed := 0
			for _, res := range results {
				if res.Changed {
					changed++
				}
			}

			r.LevelDone(level, changed, len(results), levelParallel[level])
		},
		BeforeTask: func(
			task *engine.Task,
		) {
			r.TaskStart(task.Name(), "")
		},
		AfterTask: func(
			_ *engine.Task,
			result engine.TaskResult,
		) {
			r.TaskDone(result)
		},
		OnRetry: func(
			task *engine.Task,
			attempt int,
			err error,
		) {
			r.TaskRetry(task.Name(), attempt, err)
		},
		OnSkip: func(
			task *engine.Task,
			reason string,
		) {
			r.TaskSkip(task.Name(), reason)
		},
	}
}

// nextOpName generates a human-readable task name from a prefix.
// Appends a counter suffix on collision (e.g. "get-hostname-2"), and
// skips a name that a step of the plan already has, such as one from Named.
func (o *Orchestrator) nextOpName(
	prefix string,
) string {
	for {
		o.nameCount[prefix]++

		name := prefix
		if n := o.nameCount[prefix]; n > 1 {
			name = fmt.Sprintf("%s-%d", prefix, n)
		}

		if !slices.ContainsFunc(o.plan.Tasks(), func(t *engine.Task) bool {
			return t.Name() == name
		}) {
			return name
		}
	}
}
