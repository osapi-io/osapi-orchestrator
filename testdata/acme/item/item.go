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

// Package item is the behavior acme.item, whose list, read and write give
// osapi extension generate a step of each kind. Its provider keeps no state.
package item

import (
	"context"

	"github.com/osapi-io/osapi/pkg/sdk/extension/behavior"
	"github.com/osapi-io/osapi/pkg/sdk/types"
)

// Behavior is acme.item.
var Behavior = behavior.Register(behavior.Define(
	"acme.item", "The items of the host",
	behavior.Node,
	behavior.API,
	behavior.CLI,
	behavior.Area(types.AreaConfig),
	behavior.Platform(behavior.PlatformLinux, newLinux),
	behavior.Read("list", List).
		Describe("List the items of the host").
		Example("The items of a host", ListInput{}, []Item{{Name: "a"}}),
	behavior.Read("get", Get).
		Key("name").
		Describe("Get an item of the host").
		Example("An item", GetInput{Name: "a"}, Item{Name: "a"}),
	behavior.Write("update", Update).
		Key("name").
		Describe("Set the text of an item").
		Example("A new text", UpdateInput{Name: "a", Text: "hi"}, Result{Changed: true}),
))

// ListInput is the input of list.
type ListInput struct {
	Kind string `json:"kind" doc:"The kind of the items"`
}

// GetInput is the input of get.
type GetInput struct {
	Name string `json:"name" validate:"required" doc:"The name of the item"`
}

// UpdateInput is the input of update.
type UpdateInput struct {
	Name string `json:"name" validate:"required" doc:"The name of the item"`
	Text string `json:"text" validate:"required" doc:"The text of the item"`
}

// Item is an item of the host.
type Item struct {
	Name string `json:"name" doc:"The name of the item"`
}

// Result is what update did.
type Result struct {
	Changed bool `json:"changed" doc:"Whether the host changed"`
}

// Provider is the provider of acme.item.
type Provider interface{}

// List lists the items.
func List(
	_ context.Context,
	_ Provider,
	_ ListInput,
) ([]Item, error) {
	return []Item{{Name: "a"}}, nil
}

// Get gets the item in.Name.
func Get(
	_ context.Context,
	_ Provider,
	in GetInput,
) (Item, error) {
	return Item{Name: in.Name}, nil
}

// Update sets the text of the item in.Name.
func Update(
	_ context.Context,
	_ Provider,
	_ UpdateInput,
) (Result, error) {
	return Result{Changed: true}, nil
}

// linux is the provider on Linux.
type linux struct{}

func newLinux(
	_ behavior.Host,
) (Provider, error) {
	return linux{}, nil
}
