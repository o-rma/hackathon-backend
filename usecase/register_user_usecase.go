package usecase

import (
	"db/dao"
	"db/model"

	"github.com/oklog/ulid/v2"
)

type RegisterUserUsecase struct {
	userDAO *dao.UserDAO
}

func NewRegisterUserUsecase(userDAO *dao.UserDAO) *RegisterUserUsecase {
	return &RegisterUserUsecase{userDAO: userDAO}
}

func (u *RegisterUserUsecase) Execute(name string, age int) (string, error) {
	user := model.User{
		Name: name,
		Age:  age,
	}
	if err := user.Validate(); err != nil {
		return "", err
	}

	user.ID = ulid.Make().String()
	if err := u.userDAO.Insert(user); err != nil {
		return "", err
	}
	return user.ID, nil
}