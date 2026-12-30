package model

import (
	"errors"
	"fmt"
)

var ErrInvalidUser = errors.New("invalid user")

type User struct {
	ID   string
	Name string
	Age  int
}

func (u User) Validate() error {
	if u.Name == "" || len(u.Name) > 50 {
		return fmt.Errorf("%w: name must be between 1 and 50 characters", ErrInvalidUser)
	}
	if u.Age < 20 || u.Age > 80 {
		return fmt.Errorf("%w: age must be between 20 and 80", ErrInvalidUser)
	}
	return nil
}