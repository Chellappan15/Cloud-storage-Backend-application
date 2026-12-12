package users

import (
	"cloud-storage/api/models"
	database "cloud-storage/dbconnect"
	"cloud-storage/queries"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Email    string `json:"email,omitempty"`
	Name     string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Token    string `json:"token,omitempty"`
}

func AddUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		models.JSONResponse(w, http.StatusMethodNotAllowed, false, "Method not allowed", nil)
		return
	}

	var user User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		models.JSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	var id int
	var existingHash string
	err := database.DbConfig.DB.
		QueryRow(queries.UserFind(), user.Email).
		Scan(&id, &existingHash)

	if err == nil {
		models.JSONResponse(w, http.StatusConflict, false, "User already exists", nil)
		return
	}

	if err != sql.ErrNoRows {
		log.Println(err)
		models.JSONResponse(w, http.StatusInternalServerError, false, "Database error", nil)
		return
	}

	// User doesn't exist, create the account.
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		models.JSONResponse(w, http.StatusInternalServerError, false, "Failed to hash password", nil)
		return
	}

	_, err = database.DbConfig.DB.Exec(
		queries.UserAdd(),
		user.Name,
		user.Email,
		hashedPassword,
	)

	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			models.JSONResponse(w, http.StatusConflict, false, "User already exists", nil)
			return
		}
		log.Println(err)
		models.JSONResponse(w, http.StatusInternalServerError, false, "Failed to create user", nil)
		return
	}

	token, err := UserTokenGenerator(user.Email)
	if err != nil {
		models.JSONResponse(w, http.StatusInternalServerError, false, "Failed to generate token", nil)
		return
	}

	models.JSONResponse(w, http.StatusCreated, true, "User registered successfully", map[string]interface{}{
		"name":  user.Name,
		"email": user.Email,
		"token": token,
	})
}

func LoginUser(w http.ResponseWriter, r *http.Request) {
	var user User

	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		models.JSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}

	var (
		id       int
		password []byte
	)

	err := database.DbConfig.DB.
		QueryRow(queries.UserFind(), user.Email).
		Scan(&id, &password)

	if err != nil {
		if err == sql.ErrNoRows {
			models.JSONResponse(w, http.StatusNotFound, false, "User does not exist", nil)
			return
		}

		log.Println(err)
		models.JSONResponse(w, http.StatusInternalServerError, false, "Database error", nil)
		return
	}

	if err := bcrypt.CompareHashAndPassword(password, []byte(user.Password)); err != nil {
		models.JSONResponse(w, http.StatusUnauthorized, false, "Invalid email or password", nil)
		return
	}

	token, err := UserTokenGenerator(user.Email)
	if err != nil {
		log.Println(err)
		models.JSONResponse(w, http.StatusInternalServerError, false, "Failed to generate token", nil)
		return
	}

	models.JSONResponse(w, http.StatusOK, true, "Login successful", map[string]interface{}{
		"id":    id,
		"name":  user.Name,
		"email": user.Email,
		"token": token,
	})
}
