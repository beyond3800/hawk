package auth

import "github.com/beyond3800/hawk/database"

var UserID string

func setUserID(id string) {
	UserID = id
}

func User() *database.Model{
	return &database.Model{
		UserID: UserID,
	}
}