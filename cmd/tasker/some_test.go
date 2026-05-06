package main

// import (
// 	"testing"
// 	"time"
// 	// "fmt"
// )
//
// func TestFilter(t *testing.T) {
// 	src := `
// 	- [ ] some task +mytag 
// 	- [ ] foo bar [due: 2026-05-08]
// 	- [x] done task
// 	- [ ] not a tag 2+2
// 	- [ ] not valid[due: 2026-05-08]
// 	`
// 	p := NewParser("", []byte(src))
// 	tsks := p.Parse()
//
// 	date := time.Date(2026, 5, 5, 0, 0, 0, 0, time.UTC)
// 	_ = date
// 	filter := &AndFilter {
// 		// Status: TaskStatusErr,
// 		// Status: TaskStatusDone,
// 		Due: &DateFilter{},
// 	}
//
// 	res := filterTasks(filter, tsks)
// 	for _, tsk := range res {
// 		t.Logf("%#v", tsk)
// 	}
//
// 	// for _, tsk := range tsks {
// 	// 	t.Logf("%#v", tsk)
// 	// }
// }
//
// // func TestParse(t *testing.T) {
// // 	src := `
// // 	some yapping
// //
// // 	- [ ] Another task +mytag
// //
// // 	- [x] Meo meow #tag2 due:now
// //
// // %s
// // 	- [ ] not a task
// // %s
// //
// // 	- [ ] wow a task +tttt [due: 2026-05-03] [created: 2026-03-03] [completed: 2026-03-03]
// //
// // 	ads - [ ] also not a task
// // 	`
// //
// // 	src = fmt.Sprintf(src, "```", "```")
// // 	// src, _ := os.ReadFile("../demo.md")
// //
// // 	tasks := Parse([]byte(src))
// // 	for _, tsk := range tasks {
// // 		t.Logf("%#v", tsk)
// // 	}
// // }
