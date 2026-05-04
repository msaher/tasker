package main

import (
	"time"
	"slices"
)

type AndFilter struct {
	Created *time.Time // TODO: range
	Due *time.Time // TODO: range
	Completed *time.Time // TODO: range
	Status TaskStatus
	IncludeTags []string
	ExcludeTags []string
}

func checkDate(cond *time.Time, tskDate *time.Time) bool {
	if cond == nil {
		return true
	} else if tskDate == nil {
		return false
	} else if (* cond).Equal(*tskDate) { // TODO: support ranges
		return true
	} else {
		return false
	}
}

func checkStatus(cond *AndFilter, tsk *Task) bool {
	return cond.Status == TaskStatusErr || cond.Status == tsk.Status
}

func checkTags(cond *AndFilter, tsk *Task) bool {
	for _, tag := range cond.IncludeTags {
		if !slices.Contains(tsk.Tags, tag) {
			return false
		}
	}

	for _, tag := range cond.ExcludeTags {
		if slices.Contains(tsk.Tags, tag) {
			return false
		}
	}

	return true
}

func filterTasks(cond *AndFilter, tsks []*Task) []*Task {
	result := make([]*Task, 0, len(tsks))
	for _, tsk := range tsks {
		if !checkStatus(cond, tsk) {
			continue
		}
		if !checkDate(cond.Created, tsk.Created) {
			continue
		}
		if !checkDate(cond.Due, tsk.Due) {
			continue
		}
		if tsk.Status == TaskStatusDone && !checkDate(cond.Completed, tsk.Completed) {
			continue
		}
		if !checkTags(cond, tsk) {
			continue
		}

		result = append(result, tsk)
	}
	return result
}
