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

import "github.com/osapi-io/osapi/pkg/sdk/types"

// Host-level status constants returned by the API for per-host results.
// These represent agent-side outcomes, distinct from task-level statuses
// (TaskStatusChanged, TaskStatusSkipped, etc.) which are DAG-level.
const (
	// HostStatusOk indicates the operation completed successfully on the host.
	HostStatusOk = string(types.RowStatusOK)
	// HostStatusSkipped indicates the operation is not supported on the host
	// (e.g., a Darwin host in a Linux fleet). This is NOT an error.
	HostStatusSkipped = string(types.RowStatusSkipped)
	// HostStatusNotFound indicates a read that found no item on the host,
	// such as a service that the host does not have. A read step of one host
	// gets it from a 404 with the reason not_found too. This is NOT an error:
	// only a read gives it, and a write on an item that is not there fails.
	HostStatusNotFound = string(types.ReasonNotFound)
	// HostStatusFailed indicates the operation failed on the host.
	HostStatusFailed = string(types.RowStatusFailed)
	// HostStatusTimeout indicates the host did not answer in time, so
	// nobody knows whether the operation ran there. It is a failure.
	HostStatusTimeout = string(types.RowStatusTimeout)
	// HostStatusPending indicates a change that can cut the host off, such
	// as a DNS or an interface write, ran and waits for the controller to
	// confirm it. The rescue on the host rolls it back when no confirm
	// comes. This is NOT an error.
	HostStatusPending = string(types.RowStatusPending)
)
