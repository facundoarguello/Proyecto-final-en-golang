package models

import (
	"database/sql"
	"fmt"
	"project/final/db"
	"project/final/utils"
)

type User struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}
type UserSign struct {
	ID    int64  `json:"id"`
	Email string `json:"email" binding:"required,email"`
}

type UserLogin struct {
	ID       int64  `json:"id"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

func NewUserLogin(id int64, email string) *UserSign {
	return &UserSign{
		ID:    id,
		Email: email,
	}
}

func SaveUser(user *User) (*UserSign, error) {
	query := `INSERT INTO users (email, password) VALUES (?, ?)`
	id, err := db.Insert(query, user.Email, user.Password)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return NewUserLogin(id, user.Email), nil
}

func GetUserByEmail(email string) (*UserSign, error) {
	query := `SELECT id, email FROM users WHERE email = ?`
	user, err := db.ExecuteQueryRow[UserSign](query, transfromRowUser, email)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return &user, nil
}

func transfromRowUser[T Scannable](rows T) (UserSign, error) {
	var user UserSign
	err := rows.Scan(&user.ID, &user.Email)
	if err != nil {
		return user, err
	}
	return user, nil
}

func (u *User) HashPassword() error {
	var err error
	u.Password, err = utils.HashPassword(u.Password)
	if err != nil {
		return err
	}
	return nil
}

func GetUserLoginByEmail(email string) (*UserLogin, error) {
	query := `SELECT id, email, password FROM users WHERE email = ?`
	user, err := db.ExecuteQueryRow[UserLogin](query, transfromRowUserLogin, email)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	return &user, nil
}

func transfromRowUserLogin[T Scannable](rows T) (UserLogin, error) {
	var user UserLogin
	err := rows.Scan(&user.ID, &user.Email, &user.Password)
	if err != nil {
		return user, err
	}
	return user, nil
}
