package controller

import (
	"db/usecase"
	"encoding/json"
	"log"
	"net/http"
)

type UserResForHTTPGet struct {
	Id   string `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type SearchUserController struct {
	usecase *usecase.SearchUserUsecase
}

func NewSearchUserController(usecase *usecase.SearchUserUsecase) *SearchUserController {
	return &SearchUserController{usecase: usecase}
}

func (c *SearchUserController) Handle(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		log.Println("fail: name is empty")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	users, err := c.usecase.Execute(name)
	if err != nil {
		log.Printf("fail: search user, %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	res := make([]UserResForHTTPGet, 0, len(users))
	for _, u := range users {
		res = append(res, UserResForHTTPGet{
			Id:   u.ID,
			Name: u.Name,
			Age:  u.Age,
		})
	}

	bytes, err := json.Marshal(res)
	if err != nil {
		log.Printf("fail: json.Marshal, %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}