package main

import (
	"path/filepath"
	"io/fs"
	"fmt"
	"os"
	"strings"
	"time"
)

type TaskStatus int

const (
	TaskStatusErr = iota
	TaskStatusTodo
	TaskStatusDone
)

type Task struct {
	Content string
	Filename string
	Line int
	Status TaskStatus

	Created time.Time
	Due time.Time
	Completed time.Time
	Tags []string
}

type TaskParser struct {
	Current int
	Src string
}

func (tp *TaskParser) peek() byte {
	return tp.Src[tp.Current]
}

func (tp *TaskParser) isDone() bool {
	return tp.Current == len(tp.Src)
}

func (tp *TaskParser) check(s string) bool {
	if tp.Current + len(s) > len(tp.Src) {
		return false
	}

	next := string(tp.Src[tp.Current:tp.Current+len(s)])
	if next == s {
		return true
	}
	return false
}

func (tp *TaskParser) match(s string) bool {
	if tp.check(s) {
		tp.Current += len(s)
		return true
	}
	return false
}

func (tp *TaskParser) advance() byte {
	c := tp.Src[tp.Current]
	tp.Current++
	return c
}

func (tp *TaskParser) skipSpace() {
	for !tp.isDone() && (tp.peek() == ' ' || tp.peek() == '\t'){
		tp.advance()
	}
}

func (tp *TaskParser) CurrentSrc() string {
	return tp.Src[tp.Current:]
}

func (tp *TaskParser) consumeDate() (time.Time, error) {
	var result time.Time
	var dateStr string
	length := len("YYYY-MM-DD")
	if len(tp.CurrentSrc()) < length {
		return result, fmt.Errorf("expected date; got end of line")
	}

	dateStr = tp.CurrentSrc()[:length]
	result, err := time.Parse("2006-01-02", dateStr)
	ok := err == nil
	if ok {
		tp.Current += length
	}
	return result, err
}

func (tp *TaskParser) skipIncluding(b byte) {
	for !tp.isDone() && tp.peek() != b {
		tp.advance()
	}
	if !tp.isDone() {
		tp.advance()
	}
}

// TODO: support time
func parseDate(tp *TaskParser) (time.Time, bool) {
	var res time.Time
	tp.skipSpace()
	res, err := tp.consumeDate()
	ok := err == nil && tp.match("]")
	if ok {
		return res, true
	}

	tp.skipIncluding(']')
	return res, false
}

func parseWord(tp *TaskParser) string {
	s := make([]byte, 0)
	for !tp.isDone() && (tp.peek() != ' ' && tp.peek() != '\t') {
		s = append(s, tp.advance())
	}
	return string(s)
}

func addTaskMetadata(t *Task, content string) {

	tp := TaskParser{Src: content}
	prev := byte(0)
	for !tp.isDone() {
		c := tp.advance()
		isWordBoundary := prev == 0 || prev == ' ' || prev == '\t'

		if !isWordBoundary || (c != '[' && c != '+') {
			prev = c
			continue
		}

		if c == '+' {
			tag := parseWord(&tp)
			if tag != "" {
				t.Tags = append(t.Tags, tag)
			}
		} else if tp.match("due:") { // c == '[' implied
			due, ok := parseDate(&tp)
			if ok {
				t.Due = due
			}
		} else if tp.match("created:") {
			created, ok := parseDate(&tp)
			if ok {
				t.Created = created
			}
		} else if t.Status == TaskStatusDone && tp.match("completed:") {
			completed, ok := parseDate(&tp)
			if ok {
				t.Completed = completed
			}
		}
		prev = c
	}

}

type Parser struct {
	Current int
	LineNumber int
	Src []byte
	Filename string
}

func (p *Parser) isDone() bool {
	return p.Current == len(p.Src)
}

func (p *Parser) peek() byte {
	return p.Src[p.Current]
}

func (p *Parser) advance() byte {
	next := p.Src[p.Current]
	p.Current++
	if next == '\n' {
		p.LineNumber++
	}
	return next
}

func (p *Parser) check(s string) bool {
	if p.Current + len(s) > len(p.Src) {
		return false
	}

	next := string(p.Src[p.Current:p.Current+len(s)])
	if next == s {
		return true
	}
	return false
}

func (p *Parser) match(s string) bool {
	if p.check(s) {
		p.Current += len(s)
		return true
	}
	return false
}

// doesn't consume the last '\n'
func (p *Parser) consumeLine() string {
	start := p.Current
	for !p.isDone() && p.peek() != '\n' {
		p.advance()
	}
	line := p.Src[start:p.Current]
	return string(line)
}

func (p *Parser) skipSpace() {
	for !p.isDone() {
		c := p.peek()
		if c == ' ' || c == '\t' || c == '\n' {
			p.advance()
		} else {
			return
		}
	}
}

func (p *Parser) skipCodeblock() {
	p.consumeLine()
	for !p.isDone() {
		if p.peek() == '\n' {
			p.skipSpace()
			if p.match("```") {
				break
			}
		} else {
			p.consumeLine()
		}
	}
}

func NewParser(filename string, src []byte) *Parser {
	return &Parser {
		Current: 0,
		LineNumber: 1,
		Src: src,
		Filename: filename,
	}
}

func (p *Parser) Parse() []*Task {
	tasks := make([]*Task, 0)

	for !p.isDone() {
		c := p.peek()
		switch c {
		case '\t', ' ', '\n': p.advance()
		case '`':
			if p.match("```") {
				p.skipCodeblock()
				continue
			}
			p.advance()
		case '-':
			// TODO: check "- [" only then switch on next byte and if whole
			// thing fails just advance
			var status TaskStatus = TaskStatusErr
			if p.check("- [ ]") {
				status = TaskStatusTodo
			} else if p.check("- [x]") {
				status = TaskStatusDone
			}

			if status != TaskStatusErr {
				content := p.consumeLine()
				tsk := Task {
					Content: string(content),
					Line: p.LineNumber,
					Status: status,
					Filename: p.Filename,
				}
				addTaskMetadata(&tsk, content)
				tasks = append(tasks, &tsk)
			} else {
				p.advance()
			}

		default:
			// smarter than just p.advance() because we know already
			// the entire line is useless so lets skip
			p.consumeLine()
		}

	}

	return tasks
}

func main() {
	var dir string
	if dir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		dir = cwd
	}

	filters, err := parseQuery(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}

	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		// abort if you can't read
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		if !strings.HasSuffix(p, ".md") {
			return nil
		}

		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}

		parser := NewParser(p, src)
		tasks := parser.Parse()
		tasks = filterTasksOr(filters, tasks)
		for _, tsk := range tasks {
			pth, err := filepath.Rel(dir, tsk.Filename)
			if err != nil {
				return err
			}
			fmt.Printf("%s:%d: %s\n", pth, tsk.Line, tsk.Content)
		}

		return nil
	})

	// fmt.Printf("%#v\n", filter)
}
