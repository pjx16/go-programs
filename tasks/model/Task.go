package model

import "time"

type Task struct {
	ID        uint      `json:"id"`
	Status    Status    `json:"status"`
	Desc      string    `json:"desc"`
	Priority  Priority  `json:"priority"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	DeletedAt time.Time `json:"deletedAt"`
}
