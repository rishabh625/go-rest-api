package models

import "time"

type Event struct {
	Id          int
	Name        string
	Description string
	Location    string
	DateTime    time.Time
	UserId      int
}

var events []Event

func Save(e *Event) []Event {
	events = append(events, *e)
	return events
}

func GetAllEvents() []Event {
	return events
}
