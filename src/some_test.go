package main

import (
	"testing"
	"fmt"
)

func TestParse(t *testing.T) {
	src := `
	some yapping

	- [ ] Another task +mytag

	- [x] Meo meow #tag2 due:now

%s
	- [ ] not a task
%s

	- [ ] wow a task +tttt [due: 2026-05-03] [created: 2026-03-03] [completed: 2026-03-03]

	ads - [ ] also not a task
	`

	src = fmt.Sprintf(src, "```", "```")
	// src, _ := os.ReadFile("../demo.md")

	tasks := Parse([]byte(src))
	for _, tsk := range tasks {
		t.Logf("%#v", tsk)
	}
}
