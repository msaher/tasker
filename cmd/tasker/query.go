package main

import (
	"strings"
	"fmt"
	"time"
)


// query  -> clause ("or" clause)*
// clause -> condition*
// condition -> tag | field_filter | status_filter | sort
// sort -> sort ":" (field | "file") (":desc" | ":asc")?
// tag -> "+" WORD | "-" WORD
// status_filter -> "status:" ("todo" | "done" | "cancelled")
// field_filter -> field ":" (DATE | "before:" DATE | "after:" DATE)
// field -> "due" | "created" | "completed"


type SortOrder int

const (
	SortDesc = iota
	SortAsc
)

type SortField int

const (
	SortFieldInvalid SortField = iota
    SortFieldFile
    SortFieldDue
    SortFieldCreated
    SortFieldCompleted
)

type SortOption struct {
	Field SortField
	Order SortOrder
}

func timeToday() time.Time {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	return today
}

func parseSort(arg string, so *SortOption) error {
	parts := strings.SplitN(arg, ":", 3)
	if len(parts) < 2 {
		return fmt.Errorf("%s: expected sort field", parts[0])
	}

	switch parts[1] {
	case "file": so.Field = SortFieldFile
	case "due": so.Field = SortFieldDue
	case "created": so.Field = SortFieldCreated
	case "completed": so.Field = SortFieldCompleted
	default:
		return fmt.Errorf("unknown sort field: %s", parts[1])
	}

	if len(parts) == 3 {
		switch parts[2] {
			case "desc": so.Order = SortDesc
			case "asc": so.Order = SortAsc
		default:
			return fmt.Errorf("Expected 'asc' or 'desc'. Got %s", parts[2])
		}
	}

	return nil
}

func parseDateField(arg string, filter *AndFilter) error {
	parts := strings.SplitN(arg, ":", 3)
	var dateFilter *DateFilter
	switch parts[0] {
		case "due": dateFilter = &filter.Due
		case "completed": dateFilter = &filter.Completed
		case "created": dateFilter = &filter.Created
		default: return fmt.Errorf("unknown field: %s", parts[0])
	}

	if len(parts) < 2 || parts[1] == "" {
		return fmt.Errorf("%s: expected date", parts[0])
	}

	if len(parts) == 2 {
		today := timeToday()
		switch parts[1] {
		case "today":
			dateFilter.Exact = today
			return nil
		case "tomorrow":
			dateFilter.Exact = today.AddDate(0, 0, 1)
			return nil
		case "this-week":
			day := int(today.Weekday())
			startOfWeek := today.AddDate(0, 0, -day)
			dateFilter.Start = startOfWeek
			dateFilter.End = startOfWeek.AddDate(0, 0, 7)
			return nil
		}
	}

	if parts[1] == "before" || parts[1] == "after" {
		if len(parts) != 3 {
			return fmt.Errorf("%s:%s: expected date", parts[0], parts[1])
		}

		date, err := time.ParseInLocation("2006-01-02", parts[2], time.Local)
		if err != nil {
			return fmt.Errorf("%s:%s: invalid date", parts[0], parts[1])
		}

		if parts[1] == "before" {
			dateFilter.End = date
		} else {
			dateFilter.Start = date
		}
	} else {
		exact, err := time.ParseInLocation("2006-01-02", parts[1], time.Local)
		if err != nil {
			return fmt.Errorf("%s: invalid date", parts[1])
		}

		dateFilter.Exact = exact
	}

	return nil
}

func parseQuery(argv []string) ([]*AndFilter, *SortOption, error) {
	sorting := &SortOption{}
	filters := []*AndFilter{{}}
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
				default: return filters, sorting, fmt.Errorf("unknown status: %s", parts[1])
			}
		} else if arg == "overdue" {
			filter.Due.End = timeToday().AddDate(0, 0, -1)
		} else if strings.HasPrefix(arg, "sort:") {
			err := parseSort(arg, sorting)
			if err != nil {
				return filters, sorting, err
			}
		} else {
			err := parseDateField(arg, filter)
			if err != nil {
				return filters, sorting, err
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

	return filters, sorting, nil
}
