package main

import (
	"unicode/utf8"
	"time"
	"strconv"
)

func isValidTaskDescription(d string) bool {
	return utf8.RuneCountInString(d) < 11
}

func parseRawTaskData(d []Task) ([]FormattedTask, error) {
	formattedTasks := make([]FormattedTask, 0, len(d))

	for _, v := range d {
		var newFt FormattedTask = FormattedTask{
			id: "#" + strconv.Itoa(int(v.id)),
			isDone: v.status == Done,
			title: v.desc,
			priority: string(v.priority),
			date: formatDate(v.createdAt),
		}

		formattedTasks = append(formattedTasks, newFt)
	}

	return formattedTasks, nil
}

func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}