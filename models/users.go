package models

import (
	"errors"

	"example.com/rest-api/db"
	"example.com/rest-api/utils"
)

type User struct {
	Id       int64  `json:"id,omitempty"`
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

func (u User) ValidateCredentials() (int64, error) {
	query := `select id,password from users where email=?`
	pStmt, err := db.DB.Prepare(query)
	if err != nil {
		panic(err)
	}
	defer pStmt.Close()
	res := pStmt.QueryRow(u.Email)
	var retrievedPassword string
	var id int64
	err = res.Scan(&id, &retrievedPassword)
	if err != nil {
		panic(err)
	}
	if !utils.CompareHashPassword(retrievedPassword, u.Password) {
		return 0, errors.New("Credential is Invalid")
	}
	return id, nil
}
