package main

import (
	"time"
	"slices"
)

type DateFilter struct {
	Exact  time.Time
	Start time.Time
	End  time.Time
}

func (df *DateFilter) IsZero() bool {
	return df.Exact.IsZero() && df.Start.IsZero() && df.End.IsZero()
}

type AndFilter struct {
	Created DateFilter
	Due DateFilter
	Completed DateFilter
	Status TaskStatus
	IncludeTags []string
	ExcludeTags []string
}

func checkDate(cond DateFilter, tskDate time.Time) bool {
	if cond.IsZero() { // nothing specified; pass
		return true
	} else if tskDate.IsZero() { // task has no date
		return false
	}

	if !cond.Exact.IsZero() {
		return cond.Exact.Equal(tskDate)
	} else {
		// if not specified pass; true
		// if specified make inclusive check
		before := cond.End.IsZero() || tskDate.Before(cond.End) || tskDate.Equal(cond.End)
		after := cond.Start.IsZero() || tskDate.After(cond.Start) || tskDate.Equal(cond.Start)
		return before && after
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

func checkTask(cond *AndFilter, tsk *Task) bool {
	if !checkStatus(cond, tsk) {
		return false
	}
	if !checkDate(cond.Created, tsk.Created) {
		return false
	}
	if !checkDate(cond.Due, tsk.Due) {
		return false
	}
	if tsk.Status == TaskStatusDone && !checkDate(cond.Completed, tsk.Completed) {
		return false
	}
	if !checkTags(cond, tsk) {
		return false
	}
	return true
}

// func filterTasks(cond *AndFilter, tsks []*Task) []*Task {
// 	result := make([]*Task, 0, len(tsks))
// 	for _, tsk := range tsks {
// 		if checkTask(cond, tsk) {
// 			result = append(result, tsk)
// 		}
// 	}
// 	return result
// }

func filterTasksOr(conds []*AndFilter, tsks []*Task) []*Task {
	result := make([]*Task, 0, len(tsks))
	for _, tsk := range tsks {
		for _, cond := range conds {
			if checkTask(cond, tsk) {
				result = append(result, tsk)
			}
		}
	}
	return result
}
