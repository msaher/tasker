package main

import (
	"testing"
	"fmt"
)

func TestParse(t *testing.T) {
	src := `
	some yapping

	- [ ] Another task #tag1

	- [x] Meo meow #tag2 due:now

%s
	- [ ] not a task
%s

	- [ ] wow a task

	asdfasdf asdfasdf - [ ] asdfasdf
	`

	src = fmt.Sprintf(src, "```", "```")
	// src, _ := os.ReadFile("../demo.md")

	tasks := Parse([]byte(src))
	for _, tsk := range tasks {
		t.Logf("%#v", tsk)
	}
}
