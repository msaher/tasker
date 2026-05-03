package main

import (
	"path/filepath"
	"io/fs"
	"fmt"
	"os"
	"strings"
	"flag"
)

type TaskStatus int

const (
	TaskStatusTodo = iota
	TaskStatusDone
	TaskStatusErr
)

type Task struct {
	Content string
	Filename string
	Line int
	Status TaskStatus
}

// func ParseTask(s []byte) (*Task, error) {
// 	i := 0
// 	for {
// 	}
// }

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

func (p *Parser) Parse() []Task {
	tasks := make([]Task, 0)

	for !p.isDone() {
		c := p.peek()
		switch c {
		case '\t', ' ', '\n': p.advance()
		case '`':
			if p.match("```") {
				p.skipCodeblock()
				continue
			}
		case '-':
			var status TaskStatus = TaskStatusErr
			// TODO: check "- [" only then switch on next byte and if whole
			// thing fails just advance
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
				tasks = append(tasks, tsk)
			} else {
				p.advance()
			}

		default:
			p.consumeLine()
		}

	}

	return tasks
}

func Parse(src []byte) []Task {
	p := Parser{
		Current: 0,
		LineNumber: 1,
		Src: src,
	}
	return p.Parse()
}

func main() {
	// config
	var dir string

	flag.StringVar(&dir, "dir", "", "search directory")
	flag.Parse()

	if dir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			panic(err)
		}
		dir = cwd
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
		for _, tsk := range tasks {
			pth, err := filepath.Rel(dir, tsk.Filename)
			if err != nil {
				return err
			}
			fmt.Printf("%s:%d: %s\n", pth, tsk.Line, tsk.Content)
		}

		return nil
	})
}
