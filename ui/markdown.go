package ui

import "time"

type markdown struct {
	localPath string

	filterValue string
	Body        string
	Note        string
	Modtime     time.Time
}
