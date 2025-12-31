package models

import (
	"example.com/rest-api/db"
	"example.com/rest-api/utils"
)

type User struct {
	Id       int64
	Email    string `binding:"required"`
	Password string `binding:"required"`
}

func (u User) Save() error {
	query := `INSERT INTO users(email,password) values(?,?)`
	pStmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer pStmt.Close()
	pwd, err := utils.CreateHashPassword(u.Password)
	if err != nil {
		return err
	}
	_, err = pStmt.Exec(u.Email, pwd)
	if err != nil {
		return err
	}
	return nil
}
