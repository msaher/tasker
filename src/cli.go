package main

import (
	"strings"
	"fmt"
	"time"
)

// query  -> clause ("or" clause)*
// clause -> condition*
// condition -> tag | field_filter | status_filter
// tag -> "+" WORD | "-" WORD
// status_filter -> "status:" ("todo" | "done" | "cancelled")
// field_filter -> field ":" (DATE | "before:" DATE | "after:" DATE)
// field -> "due" | "created" | "completed"

func parseDateField(arg string, filter *AndFilter) error {
	parts := strings.SplitN(arg, ":", 3)
	if len(parts) < 2 {
		return fmt.Errorf("%s: expected date", parts[0])
	}
	var dateFilter *DateFilter
	switch parts[0] {
		case "due": dateFilter = &filter.Due
		case "completed": dateFilter = &filter.Completed
		case "created": dateFilter = &filter.Created
	}

	if parts[1] == "before" || parts[1] == "after" {
		if len(parts) != 3 {
			return fmt.Errorf("%s:%s: expected date", parts[0], parts[1])
		}

		date, err := time.Parse("2006-01-02", parts[2])
		if err != nil {
			return fmt.Errorf("%s:%s: invalid date", parts[0], parts[1])
		}

		if parts[1] == "before" {
			dateFilter.End = date
		} else {
			dateFilter.Start = date
		}
	} else {
		exact, err := time.Parse("2006-01-02", parts[1])
		if err != nil {
			return fmt.Errorf("%s: invalid date", parts[1])
		}

		dateFilter.Exact = exact
	}

	return nil
}

func parseQuery(argv []string) ([]*AndFilter, error) {
	filters := []*AndFilter{&AndFilter{}}
	filter := filters[0]
	for _, arg := range argv {
		if arg == "or" {
			// create a new filter and set it as the current one
			filter = &AndFilter{}
			filters = append(filters, filter)
		} else if strings.HasPrefix(arg, "-") { // tags
			filter.ExcludeTags = append(filter.ExcludeTags, arg[1:])
		} else if strings.HasPrefix(arg, "+") {
			filter.IncludeTags = append(filter.IncludeTags, arg[1:])
		} else if strings.HasPrefix(arg, "status:") {
			parts := strings.SplitN(arg, ":", 2)
			switch parts[1] {
				case "todo": filter.Status = TaskStatusTodo
				case "done": filter.Status = TaskStatusDone
				default: return filters, fmt.Errorf("unknown status: %s", parts[1])
			}
		} else {
			err := parseDateField(arg, filter)
			if err != nil {
				return filters, err
			}
		}
	}

	// set sane defaults
	for _, f := range filters {
		// default for task status
		// if Completed is specified and no status default to done
		if f.Status == TaskStatusErr {
			if !f.Completed.IsZero() {
				f.Status = TaskStatusDone
			} else {
				f.Status = TaskStatusTodo
			}
		}
	}

	return filters, nil
}
