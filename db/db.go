package db

import (
	"database/sql"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func init() {
	InitDB()
	createTables()
}

func InitDB() {
	var err error
	DB, err = sql.Open("sqlite3", "api.db")
	if err != nil {
		panic(err)
	}
	DB.SetMaxIdleConns(10)
	DB.SetMaxOpenConns(5)
}

func createTables() {
	var createDBSQL = `CREATE TABLE  IF NOT EXISTS events(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		datetime DATETIME NOT NULL,
		user_id integer,
		FOREIGN KEY(user_id) REFERENCES users(id));`
	_, err := DB.Exec(createDBSQL)
	if err != nil {
		panic(err)
	}
	var usersDBSQL = `CREATE TABLE  IF NOT EXISTS users(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL);`
	_, err = DB.Exec(usersDBSQL)
	if err != nil {
		panic(err)
	}

	var registrationDBSQL = `CREATE TABLE  IF NOT EXISTS registrations(
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL 
		event_id INTEGER NOT NULL
		FOREIGNKEY registrations(user_id) REFERENCES users(id),
		FOREIGNKEY registrations(event_id) REFERENCES events(id),
		);`
	_, err = DB.Exec(registrationDBSQL)
	if err != nil {
		panic(err)
	}
}
