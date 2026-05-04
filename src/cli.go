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

// type QueryParser struct {
// 	tokens []string
// 	current int
// }
//
// func (p *QueryParser) peek() string {
// 	return p.tokens[p.current]
// }
//
// func (p *QueryParser) advance() string {
// 	w := p.tokens[p.current]
// 	p.current++
// 	return w
// }

// func parseDateField(parts []string) {
// 	if len(parts) < 2 {
// 		return nil, fmt.Errorf("%s: expected date", name)
// 	} else {
// 		// TODO: support smart dates like +5d or 6pm
// 		due, err := time.Parse("2006-01-02", parts[1])
// 		if err != nil {
// 			return nil, fmt.Errorf("due: invalid date")
// 		}
// 		filter.Due = &DateFilter{Exact: due}
// 	}
// }

func parseQuery(argv []string) (*AndFilter, error) {
	filter := &AndFilter{}
	for _, arg := range argv {
		// tags
		if strings.HasPrefix(arg, "-") {
			filter.ExcludeTags = append(filter.ExcludeTags, arg[1:])
		} else if strings.HasPrefix(arg, "+") {
			filter.IncludeTags = append(filter.IncludeTags, arg[1:])
		} else {
			// parse dates
			parts := strings.SplitN(arg, ":", 3)
			if len(parts) < 2 {
				return nil, fmt.Errorf("%s: expected date", parts[0])
			} else {
				// TODO: support ranges
				exact, err := time.Parse("2006-01-02", parts[1])
				if err != nil {
					return nil, fmt.Errorf("%s: invalid date", parts[1])
				}

				dateFilter := &DateFilter{Exact: exact}
				switch parts[0] {
				case "due": filter.Due = dateFilter
				case "completed": filter.Completed = dateFilter
				case "created": filter.Created = dateFilter
				}
			}
		}
	}

	return filter, nil
}

// func (p *QueryParser) field_filter() {
//
// }
//
// func (p *QueryParser) condition() {
// }
//
// func (p *QueryParser) Parse() {
//
// }

//
// func (p *QueryParser) consumeWord() {
//
// }
//
// func (p *QueryParser) peek() byte {
// 	return p.Src[p.Current]
// }
//
// func (p *QueryParser) isDone() bool {
// 	return p.Current == len(p.Src)
// }
//
// func (p *QueryParser) Parse() {
//
// }
