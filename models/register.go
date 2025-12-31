package models

import "example.com/rest-api/db"

func (e Event) RegisterEvent(userId int64) (int64, error) {
	query := `INSERT INTO registrations(user_id,event_id) values(?,?);`
	prepareStmt, err := db.DB.Prepare(query)
	if err != nil {
		return 0, err
	}
	defer prepareStmt.Close()
	rows, err := prepareStmt.Exec(userId, e.Id)
	if err != nil {
		return 0, err
	}
	return rows.LastInsertId()
}

func (e Event) CancelRegisteredEvent(userId int64) (int64, error) {
	query := `Delete from registrations where user_id =? AND event_id =?;`
	prepareStmt, err := db.DB.Prepare(query)
	if err != nil {
		return 0, err
	}
	defer prepareStmt.Close()
	rows, err := prepareStmt.Exec(userId, e.Id)
	if err != nil {
		return 0, err
	}
	return rows.LastInsertId()
}
