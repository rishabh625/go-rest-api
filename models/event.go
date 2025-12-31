package models

import (
	"fmt"
	"time"

	"example.com/rest-api/db"
)

type Event struct {
	Id          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	DateTime    time.Time `json:"datetime"`
	UserId      int       `json:"uid"`
}

func (e Event) Save() Event {
	query := `Insert INTO events(name,description,location,datetime,user_id)values(?,?,?,?,?)`
	stmt, err := db.DB.Prepare(query)
	defer stmt.Close()
	if err != nil {
		panic(err)
	}
	res, err := stmt.Exec(e.Name, e.Description, e.Location, e.DateTime, e.UserId)
	if err != nil {
		panic(err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		panic(err)
	}
	e.Id = id
	return e
}

func GetAllEvents() []Event {
	query := `Select * from events`
	rows, err := db.DB.Query(query)
	if err != nil {
		panic(err)
	}
	var events []Event
	for rows.Next() {
		var event Event
		err := rows.Scan(&event.Id, &event.Name, &event.Location, &event.Description, &event.DateTime, &event.UserId)
		if err != nil {
			panic(err)
		}
		events = append(events, event)
	}
	return events
}

func GetEvent(id int64) Event {
	var event Event
	query := "select * from events where id = ?"
	prepareStmt, err := db.DB.Prepare(query)
	if err != nil {
		panic(err)
	}
	defer prepareStmt.Close()
	res, err := prepareStmt.Query(id)
	if err != nil {
		panic(err)
	}
	d := res.Next()
	if d {
		res.Scan(&event.Id, &event.Name, &event.Location, &event.Description, &event.DateTime, &event.UserId)
	}
	res.Close()
	return event
}

func (event Event) UpdateEvent() error {
	query := `update events
	 set name=?, description=?, location=?,datetime=?
	where id=?;`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		panic(err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(event.Name, event.Description, event.Location, event.DateTime, event.Id)
	if err != nil {
		fmt.Println("Error in updating db: ")
		return err
	}
	return nil
}

func (event Event) DeleteEvent() error {
	query := `Delete from events where id= ?`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		panic(err)
	}
	defer stmt.Close()
	_, err = stmt.Exec(event.Id)
	if err != nil {
		return err
	}
	return nil
}
