package users

import (
	"cloud-storage/api/models"
	database "cloud-storage/dbconnect"
	"cloud-storage/queries"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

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
	err := database.DbConfig.DB.
		QueryRow(queries.UserFind(), user.Email).
		Scan(&id)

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

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	var userID int
	var user User

	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	req_err := json.NewDecoder(r.Body).Decode(&user)

	if req_err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	userExists := database.DbConfig.DB.QueryRow(queries.UserFind(), user.Email)
	userExists.Scan(&userID)
	if userExists.Err() == sql.ErrNoRows {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	} else if userExists.Err() != nil {
		log.Println("Error checking user existence: ", userExists.Err())
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	_, err := database.DbConfig.DB.Exec(queries.DeleteUser(), userID)
	if err != nil {
		log.Println("Error deleting user: ", err)
		http.Error(w, "Failed to delete user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "User deleted successfully")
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
