package main

import (
	"testing"
	"fmt"
)

func TestParse(t *testing.T) {
	src := `
	some yapping

	- [ ] Another task #tag1

	- [ ] Meo meow #tag2 due:now

	%s
	- [ ] not a task
	%s

	- [ ] wow a task
	`

	src = fmt.Sprintf(src, "```", "```")

	tasks := Parse([]byte(src))
	for _, tsk := range tasks {
		t.Logf("%#v", tsk)
	}
}
