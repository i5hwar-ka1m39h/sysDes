package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/i5hwar-ka1m39h/sysDes/url_shortner/db"
	"github.com/i5hwar-ka1m39h/sysDes/url_shortner/utils"
	"github.com/jackc/pgx/v5/pgtype"
)

type UserHandler struct {
	dbQ *db.Queries
}

func NewUserHandler(dbQ *db.Queries) *UserHandler {
	return &UserHandler{
		dbQ: dbQ,
	}
}

type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type CreateUserResponse struct {
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (usrHandler *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {

	var body CreateUserRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		utils.SendErrResponse(w, http.StatusInternalServerError, err.Error())
	}

	if body.Email == "" || body.Name == "" || body.Password == "" {
		utils.SendErrResponse(w, http.StatusBadRequest, "contents of body are empty")
	}

	hash, err := utils.HashPassword(body.Password)
	if err != nil {
		utils.SendErrResponse(w, http.StatusInternalServerError, "something went wrong")
	}
	dbUser, err := usrHandler.dbQ.CreateUser(r.Context(), db.CreateUserParams{
		Name:     pgtype.Text{String: body.Name, Valid: true},
		Email:    body.Email,
		Password: hash,
	})

	if err != nil {
		utils.SendErrResponse(w, http.StatusInternalServerError, "something went wrong")
	}

	var createdT, updatedT time.Time

	if t1, ok1 := dbUser.Createat.(time.Time); ok1 {
		createdT = t1
	}

	if t2, ok2 := dbUser.Updatedat.(time.Time); ok2 {
		updatedT = t2
	}

	utils.JSONRespSend(w, http.StatusAccepted,
		CreateUserResponse{
			Name:      dbUser.Name.String,
			Email:     dbUser.Email,
			CreatedAt: createdT,
			UpdatedAt: updatedT,
		})

}

type GetUsersResponse struct {
}

func (usrHandler *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {

}
