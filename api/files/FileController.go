package fileController

import (
	"cloud-storage/api/models"
	"cloud-storage/api/storage/maincontroller"
	"cloud-storage/api/users"
	database "cloud-storage/dbconnect"
	"cloud-storage/queries"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
)

func FileUploadHandler(w http.ResponseWriter, r *http.Request) {
	// Authenticate user
	auth_token := r.Header.Get("auth-token")
	if auth_token == "" {
		models.JSONResponse(w, http.StatusNoContent, false, "Please login to authenticate yourself", nil)
		return
	}
	userMail, authenticateUser, token_err := users.UserTokenValidator(r.Header.Get("auth-token"))
	if !authenticateUser {
		models.JSONResponse(w, http.StatusUnauthorized, false, "Error authenticating. Kindly log in again.", nil)
		return
	}
	if token_err != nil {
		models.JSONResponse(w, http.StatusUnauthorized, false, token_err.Error(), nil)
		return
	}

	// File upload
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		models.JSONResponse(w, http.StatusBadRequest, false, err.Error(), nil)
		return
	}
	var path string = r.FormValue("path")
	file, handler, err := r.FormFile("file")
	if err != nil {
		models.JSONResponse(w, http.StatusBadRequest, false, "Error retrieving the file", nil)
		return
	}
	defer file.Close()
	file_reader := io.Reader(file)
	done, err := maincontroller.FileUpload(models.FileDetails{
		FileReader:    &file_reader,
		FileName:      handler.Filename,
		FileExtension: filepath.Ext(handler.Filename),
		Usermail:      userMail,
		Path:          path,
		FileSize:      handler.Size,
		FileType:      strings.Split(handler.Header.Get("Content-Type"), "/")[1],
	})
	if done {
		models.JSONResponse(w, http.StatusOK, true, "File uploaded successfully", nil)
		return
	} else {
		log.Println(err)
		models.JSONResponse(w, http.StatusBadRequest, false, "Invalid request", nil)
	}
}

func FileAccessHandler(w http.ResponseWriter, r *http.Request) {
	// Authenticate user
	auth_token := r.Header.Get("auth-token")
	if auth_token == "" {
		models.JSONResponse(w, http.StatusNoContent, false, "Please login to authenticate yourself", nil)
		return
	}
	userMail, authenticateUser, token_err := users.UserTokenValidator(r.Header.Get("auth-token"))
	if !authenticateUser {
		models.JSONResponse(w, http.StatusUnauthorized, false, "Error authenticating. Kindly log in again.", nil)
		return
	}
	if token_err != nil {
		models.JSONResponse(w, http.StatusUnauthorized, false, token_err.Error(), nil)
		return
	}

	// File access provider
	type Username struct {
		AccessNeededUserMail string `json:"AccessNeededUserMail"`
		FileId               int    `json:"fileId"`
	}
	var accessToBeProvided Username
	json.NewDecoder(r.Body).Decode(&accessToBeProvided)

	if accessToBeProvided.AccessNeededUserMail == "" {
		models.JSONResponse(
			w,
			http.StatusBadRequest,
			false,
			"Please provide a valid user to grant access to",
			nil,
		)
		return
	}

	rows, err := database.DbConfig.DB.Query(
		queries.BulkUserFindQuery(),
		accessToBeProvided.AccessNeededUserMail,
		userMail,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var userIDs []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			log.Fatal(err)
		}
		userIDs = append(userIDs, id)
	}

	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}

	_, err = database.DbConfig.DB.Exec(queries.FileAccessQuery(), userIDs[0], userIDs[1], accessToBeProvided.FileId)
	if err != nil {
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Error adding file access",
			nil,
		)
		return
	}
	models.JSONResponse(
		w,
		http.StatusOK,
		true,
		"File access granted successfully",
		nil,
	)
}

func FileDeletehandler(w http.ResponseWriter, r *http.Request) {
	// Authenticate user
	auth_token := r.Header.Get("auth-token")
	if auth_token == "" {
		models.JSONResponse(w, http.StatusNoContent, false, "Please login to authenticate yourself", nil)
		return
	}
	userMail, authenticateUser, token_err := users.UserTokenValidator(r.Header.Get("auth-token"))
	if !authenticateUser {
		models.JSONResponse(w, http.StatusUnauthorized, false, "Error authenticating. Kindly log in again.", nil)
		return
	}
	if token_err != nil {
		models.JSONResponse(w, http.StatusUnauthorized, false, token_err.Error(), nil)
		return
	}

	var userId int
	var password string
	err := database.DbConfig.DB.QueryRow(queries.UserFind(), userMail).Scan(&userId, &password)
	if err != nil {
		models.JSONResponse(w, http.StatusUnauthorized, false, "User not found", nil)
		return
	}

	var FileId models.FileDeleteDetails
	json.NewDecoder(r.Body).Decode(&FileId)
	fmt.Println(userId, FileId)
	var fileDetails models.PartialUserFileDetails
	err = database.DbConfig.DB.QueryRow(queries.CheckFileExist(), userId, FileId.Id).Scan(&fileDetails.ID, &fileDetails.FileName, &fileDetails.FileLocation)
	if err != nil {
		models.JSONResponse(w, http.StatusBadRequest, false, "Requested file doesn't exist", nil)
		return
	}

	err = maincontroller.DeleteFile(fileDetails)
	if err != nil {
		models.JSONResponse(w, http.StatusUnauthorized, false, "Error deleting the file", nil)
		return
	}

	_, err = database.DbConfig.DB.Exec(queries.RemoveFileEntry(), fileDetails.ID)
	if err != nil {
		models.JSONResponse(w, http.StatusConflict, false, "Error updating database", nil)
		return
	}

	models.JSONResponse(w, http.StatusContinue, true, "File deleted successfully!", nil)
}
