package main

import (
	"testing"
	"strings"
)

func TestParseFile(t *testing.T) {

	tests := []struct {
		Name string
		Src string
		NumTasks int
	} {
		{
			Name: "simple",
			Src: `test
			# demo markdown file
			test

			- [ ] task 1
			- [ ] task 2
			`,
			NumTasks: 2,
		},
		{
			Name: "codeblock_aware",
			Src: strings.Join([]string{
				"# demo markdown file",
				"test",
				"",
				"- [ ] task 1",
				"- [ ] task 2",
				"```",
				"- [ ] Not a task",
				"```",
			}, "\n"),
			NumTasks: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			src := strings.TrimSpace(tt.Src)
			tasks := NewParser("", []byte(src)).Parse()
			got := len(tasks)
			if got != tt.NumTasks {
				t.Errorf("got %d, want %d", tt.NumTasks, got)
			}
		})
	}
}
