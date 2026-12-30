package controller

import (
	"db/model"
	"db/usecase"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type UserReqForHTTPPost struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type UserResForHTTPPost struct {
	Id string `json:"id"`
}

type RegisterUserController struct {
	usecase *usecase.RegisterUserUsecase
}

func NewRegisterUserController(usecase *usecase.RegisterUserUsecase) *RegisterUserController {
	return &RegisterUserController{usecase: usecase}
}

func (c *RegisterUserController) Handle(w http.ResponseWriter, r *http.Request) {
	var req UserReqForHTTPPost
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "fail to decode json\n", http.StatusBadRequest)
		return
	}

	id, err := c.usecase.Execute(req.Name, req.Age)
	if err != nil {
		if errors.Is(err, model.ErrInvalidUser) {
			http.Error(w, "fail to validate json\n", http.StatusBadRequest)
			return
		}
		log.Printf("fail: register user, %v\n", err)
		http.Error(w, "fail to register user", http.StatusInternalServerError)
		return
	}

	res := UserResForHTTPPost{Id: id}
	bytes, err := json.Marshal(res)
	if err != nil {
		log.Printf("fail: json.Marshal, %v\n", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(bytes)
}