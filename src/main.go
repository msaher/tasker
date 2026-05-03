package main

import (
	"fmt"
	"regexp"
	"bufio"
	"os"
)

type Task struct {
	Content string
	Filename string
	Line int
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
			} else if p.check("- [ ]") || p.check("- [x]") {
				content := p.consumeLine()
				tasks = append(tasks, Task {Content: string(content), Line: p.LineNumber})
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
	// TODO: wont work inside code blocks. dumb
	reg := regexp.MustCompile(`^\s*- \[`)

	file, err := os.Open("demo.md")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if reg.MatchString(line) {
			fmt.Println(line)
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
}
