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

func Parse(src []byte) []Task {
	current := 0
	linenr := 1
	codeblock := false
	tasks := make([]Task, 0)

	for current != len(src) {
		c := src[current]

		if c == ' ' || c == '\t' {
			current++
			continue
		}
		if c == '\n' {
			linenr++
			current++
			continue
		}

		if c == '`' { // check codeblock mode
			if current + 2 >= len(src) { // file ends
				current++
				continue
			}
			if string(src[current:current+3]) == "```" {
				codeblock = !codeblock
				current = current + 3
				continue
			}
		}

		if c == '-' && !codeblock {
			if current + 4 >= len(src) { // file ends
				current++
				continue
			}

			next := string(src[current:current+5])
			if next == "- [ ]" || next == "- [x]" {
				// consume line
				i := current
				for i < len(src) && src[i] != '\n' {
					i++
				}
				content := src[current:i]
				tasks = append(tasks, Task {Content: string(content), Line: linenr})
				current = current + 5
				continue
			} else {
				current++
			}
		}

		current++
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
