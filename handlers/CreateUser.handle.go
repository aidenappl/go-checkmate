package handlers

import "github.com/aidenappl/go-checkmate/structs"

// CreateUser is a stub until checkmate has a database: it echoes the user back.
func CreateUser(req structs.User) (*structs.User, error) {
	return &req, nil
}
