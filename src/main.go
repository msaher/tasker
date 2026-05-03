package main

import (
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

type Parser struct {
	Current int
	LineNumber int
	Codeblock bool
	Src []byte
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

func Parse(src []byte) []Task {
	p := Parser{
		Current: 0,
		LineNumber: 1,
		Codeblock: false,
		Src: src,
	}
	tasks := make([]Task, 0)

	for !p.isDone() {
		c := p.peek()
		switch c {
		case '\t', ' ', '\n': p.advance()
		case '`':
			if p.match("```") {
				p.Codeblock = !p.Codeblock
			} else {
				p.advance()
			}

		case '-':
			if p.Codeblock {
				p.advance()
				continue
			}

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
				tsk := Task {Content: string(content), Line: p.LineNumber, Status: status}
				tasks = append(tasks, tsk)
			} else {
				p.advance()
			}

		default:
			p.advance()
		}

	}

	return tasks
}

func main() {
}
