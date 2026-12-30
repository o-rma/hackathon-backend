package usecase

import (
	"db/dao"
	"db/model"
)

type SearchUserUsecase struct {
	userDAO *dao.UserDAO
}

func NewSearchUserUsecase(userDAO *dao.UserDAO) *SearchUserUsecase {
	return &SearchUserUsecase{userDAO: userDAO}
}

func (u *SearchUserUsecase) Execute(name string) ([]model.User, error) {
	return u.userDAO.FindByName(name)
}