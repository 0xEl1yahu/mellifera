package graph

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// checker collects every problem with one plan while it's decoded and checked.
type checker struct {
	g      Graph
	errs   []error
	broken map[string]bool // paths that didn't decode, so say nothing more of them
}

// noTask is the task index for a problem that isn't about one task.
const noTask = -1

// add records a problem with a field of task i, or of the plan itself if i is
// noTask. A task without an ID is named by its place: "tasks[2].title".
func (c *checker) add(i int, field string, kind error, format string, a ...any) {
	path, task := pathOf(i, field), ""
	if i != noTask {
		task = c.g.Tasks[i].ID
	}
	for p := path; p != ""; p = p[:max(strings.LastIndex(p, "."), 0)] {
		if c.broken[p] {
			return
		}
	}
	if task == "" {
		field = path
	}
	c.errs = append(c.errs, Problem{Task: task, Field: field, Text: fmt.Sprintf(format, a...), Kind: kind})
}

// wrongType records that a field didn't decode.
func (c *checker) wrongType(i int, field, want string) {
	c.add(i, field, ErrWrongType, "wrong type: want %s", want)
	c.broken[pathOf(i, field)] = true
}

func pathOf(i int, field string) string {
	if i == noTask {
		return field
	}
	return strings.TrimSuffix(fmt.Sprintf("tasks[%d].%s", i, field), ".")
}

// decode fills c.g from raw. It decodes field by field, rather than in one
// call to json.Unmarshal, because that stops at the first bad field, and
// matches field names ignoring case. It reports false if there's nothing to
// check.
func (c *checker) decode(raw []byte) bool {
	if err := json.Unmarshal(raw, new(any)); err != nil {
		c.add(noTask, "", ErrBadJSON, "not valid JSON: %v", err)
		return false
	}
	var milestones, tasks []json.RawMessage
	if !c.object(noTask, "", raw, map[string]any{
		"version": &c.g.Version, "plan": &c.g.Plan, "milestones": &milestones, "tasks": &tasks,
	}) {
		return false
	}
	c.g.Milestones = make([]Milestone, len(milestones))
	for i, raw := range milestones {
		m := &c.g.Milestones[i]
		c.object(noTask, fmt.Sprintf("milestones[%d]", i), raw, map[string]any{"id": &m.ID, "name": &m.Name})
	}
	c.g.Tasks = make([]Task, len(tasks))
	for i, raw := range tasks {
		t := &c.g.Tasks[i]
		var resources json.RawMessage
		c.object(i, "", raw, map[string]any{
			"id": &t.ID, "title": &t.Title, "instructions": &t.Instructions,
			"depends_on": &t.DependsOn, "milestone": &t.Milestone,
			"effort": &t.Effort, "intelligence": &t.Intelligence, "resources": &resources,
			"creates": &t.Creates, "area": &t.Area, "done_when": &t.DoneWhen,
		})
		if resources != nil && string(resources) != "null" {
			t.Resources = &Resources{}
			c.object(i, "resources", resources, map[string]any{"cpu": &t.Resources.CPU, "memory": &t.Resources.Memory})
		}
		// Left out and [] mean the same, so they must load the same.
		for _, list := range []*[]string{&t.DependsOn, &t.Creates, &t.Area, &t.DoneWhen} {
			if *list == nil {
				*list = []string{}
			}
		}
	}
	return true
}

// object decodes one JSON object into dst, which maps each field name to where
// its value goes. It reports false if raw isn't an object.
func (c *checker) object(i int, field string, raw json.RawMessage, dst map[string]any) bool {
	var values map[string]json.RawMessage
	if json.Unmarshal(raw, &values) != nil {
		c.wrongType(i, field, "an object")
		return false
	}
	// Decode everything before reporting anything: a problem names its task
	// by ID, and the ID may be the last field.
	failed := map[string]bool{}
	for name, value := range values {
		if d, ok := dst[name]; ok && json.Unmarshal(value, d) != nil {
			failed[name] = true
		}
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		path := strings.TrimPrefix(field+"."+name, ".")
		if d, ok := dst[name]; !ok {
			c.add(i, path, ErrUnknownField, "unknown field")
		} else if failed[name] {
			c.wrongType(i, path, typeName(d))
		}
	}
	return true
}

// typeName says what a field wants, from where its value goes.
func typeName(dst any) string {
	switch dst.(type) {
	case *string, **string:
		return "a string"
	case *int:
		return "a whole number"
	case **float64:
		return "a number"
	case *[]string:
		return "a list of strings"
	default:
		return "a list"
	}
}

// result is every problem found, or nil.
func (c *checker) result() error { return errors.Join(c.errs...) }
