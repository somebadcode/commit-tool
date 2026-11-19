/*
 * SPDX-License-Identifier: EUPL-1.2
 * SPDX-License-Name: European Union Public License 1.2
 *
 * See the NOTICE and LICENSE files in the repository root for attribution and full license details.
 */

package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"codeberg.org/somebadcode/commit-tool/cli/bindings"
)

type UnknownCommandError struct {
	Name string
}

func (e *UnknownCommandError) Error() string {
	return fmt.Sprintf("%s: unknown command", e.Name)
}

type AlreadyExistsError struct {
	Name string
}

func (e *AlreadyExistsError) Error() string {
	return fmt.Sprintf("%s: command already exists", e.Name)
}

type Executor interface {
	Execute(context.Context, *CLI) error
}

type Prioritizer interface {
	Priority() int
}

type taskInfo struct {
	name     string
	node     Executor
	priority int
}

type CLI struct {
	bindings *bindings.Bindings
	tasks    []taskInfo
	stdin    io.Reader
	stdout   io.Writer
	stderr   io.Writer
}

// ErrStop is a sentinel error that can be returned by an Executor to prevent the execution of subsequent tasks
// in the CLI task list that's populated by CLI.Parse.
var ErrStop = errors.New("stop execution")

func New(option ...Option) *CLI {
	cli := &CLI{
		bindings: bindings.New(),
		tasks:    make([]taskInfo, 0, 4),
		stdin:    os.Stdin,
		stdout:   os.Stdout,
		stderr:   os.Stderr,
	}

	for _, opt := range option {
		opt(cli)
	}

	return cli
}

func (c *CLI) Stdin() io.Reader {
	return c.stdin
}

func (c *CLI) Stdout() io.Writer {
	return c.stdout
}

func (c *CLI) Stderr() io.Writer {
	return c.stderr
}

// Register will register a bindings.Node using the specified name. Reusing a name will return an AlreadyExistsError and
// there's no way to remove an already registered bindings.Node.
func (c *CLI) Register(name string, node bindings.Node, options ...bindings.Option) error {
	if ok := c.bindings.Has(name); ok {
		return &AlreadyExistsError{
			Name: name,
		}
	}

	c.bindings.BindNode(name, node, options...)

	return nil
}

// Parse will iterate over the arguments and let bindings.Node assign values to bound variables and fields.
func (c *CLI) Parse(args []string) error {
	c.tasks = c.tasks[:0]

	for len(args) > 0 {
		prev := len(args)

		rem, err := c.bindings.Parse(args, func(keyword string, node bindings.Node) {
			if executor, ok := node.(Executor); ok {
				c.appendTask(keyword, executor)
			}
		})

		if err != nil {
			return fmt.Errorf("parse: %w", err)
		}

		if len(rem) == prev {
			return &UnknownCommandError{
				Name: args[0],
			}
		}

		args = rem
	}

	return nil
}

// Execute will execute tasks (Executor) in order they occur after sorting them based on the priority reported by the
// optional Prioritizer implementation of the registered bindings.Node. Nodes have a priority of 0 by default and
// the sorting is stable. Higher priority means that it will be executed earlier. The passed in context is passed onto
// nodes unchanged. Cancellation of the context will be propagated down to all the executed tasks.
func (c *CLI) Execute(ctx context.Context) error {
	slices.SortStableFunc(c.tasks, func(a, b taskInfo) int {
		return cmp.Compare(b.priority, a.priority)
	})

	for _, t := range c.tasks {
		err := t.node.Execute(ctx, c)
		if err != nil {
			if errors.Is(err, ErrStop) {
				return nil
			}

			return fmt.Errorf("%s: %w", t.name, err)
		}
	}

	return nil
}

func (c *CLI) appendTask(name string, node Executor) {
	var prio int
	if p, ok := node.(Prioritizer); ok {
		prio = p.Priority()
	}

	c.tasks = append(c.tasks, taskInfo{
		name:     name,
		node:     node,
		priority: prio,
	})
}
