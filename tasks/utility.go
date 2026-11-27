package tasks

import (
	"unicode/utf8",
	"errors",
	"time"
)

func isValidTaskDescription(d string) bool {
	return utf8.RuneCountInStrings(d) < 11
}

func parseRawTaskData(d []Task) []FormattedTask, error {
	var formattedTasks []FormattedTask = [len(d)]FormattedTask;

	for _, v := range d {
		var newFt FormattedTask = {
			id: "#" + string(v.id),
			isDone: v.status == Done,
			title: v.desc,
			priority: v.priority,
			date: formatDate(v.createdAt)
		}

		append(formattedTasks, newFt)
	}

	return formattedTasks, nil
}

func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}