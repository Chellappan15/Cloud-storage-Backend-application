package fileController

import (
	"cloud-storage/api/models"
	"cloud-storage/api/storage/maincontroller"
	"cloud-storage/api/users"
	database "cloud-storage/dbconnect"
	"cloud-storage/queries"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
)

func FileUploadHandler(w http.ResponseWriter, r *http.Request) {
	// Authenticate user
	auth_token := r.Header.Get("auth-token")
	if auth_token == "" {
		models.JSONResponse(w, http.StatusUnauthorized, false, "Please login to authenticate yourself", nil)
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
	const maxUploadSize = 10 << 20
	// Leave room for multipart headers and fields in the request body.
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize+(64<<10))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			models.JSONResponse(w, http.StatusRequestEntityTooLarge, false, "Upload exceeds the 10 MiB limit", nil)
			return
		}
		models.JSONResponse(w, http.StatusBadRequest, false, "Invalid multipart upload", nil)
		return
	}
	var path string = r.FormValue("path")
	file, handler, err := r.FormFile("file")
	if err != nil {
		models.JSONResponse(w, http.StatusBadRequest, false, "Error retrieving the file", nil)
		return
	}
	defer file.Close()
	if handler.Size > maxUploadSize {
		models.JSONResponse(w, http.StatusRequestEntityTooLarge, false, "Upload exceeds the 10 MiB limit", nil)
		return
	}

	mediaType, _, err := mime.ParseMediaType(handler.Header.Get("Content-Type"))
	_, fileType, hasSubtype := strings.Cut(mediaType, "/")
	if err != nil || !hasSubtype || fileType == "" {
		fileType = "octet-stream"
	}
	file_reader := io.Reader(file)
	done, err := maincontroller.FileUpload(models.FileDetails{
		FileReader:    &file_reader,
		FileName:      handler.Filename,
		FileExtension: filepath.Ext(handler.Filename),
		Usermail:      userMail,
		Path:          path,
		FileSize:      handler.Size,
		FileType:      fileType,
	})
	if done {
		models.JSONResponse(w, http.StatusOK, true, "File uploaded successfully", nil)
		return
	} else {
		log.Println(err)
		models.JSONResponse(w, http.StatusBadRequest, false, "Invalid request", nil)
	}
}

func FileDownloadHandler(w http.ResponseWriter, r *http.Request) {
	userEmail, valid, err := users.UserTokenValidator(r.Header.Get("auth-token"))
	if err != nil || !valid || userEmail == "" {
		models.JSONResponse(w, http.StatusUnauthorized, false, "Please sign in again", nil)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		models.JSONResponse(w, http.StatusBadRequest, false, "A valid file ID is required", nil)
		return
	}

	var file models.PartialUserFileDetails
	err = database.DbConfig.DB.QueryRowContext(r.Context(), queries.OwnedFileForDownload(), userEmail, id).
		Scan(&file.FileName, &file.FileLocation)
	if errors.Is(err, sql.ErrNoRows) {
		models.JSONResponse(w, http.StatusNotFound, false, "File not found", nil)
		return
	}
	if err != nil {
		log.Printf("Look up file for download: %v", err)
		models.JSONResponse(w, http.StatusInternalServerError, false, "Could not look up the file", nil)
		return
	}

	downloadURL, err := maincontroller.GenerateDownloadURL(file)
	if err != nil {
		log.Printf("Sign file download: %v", err)
		models.JSONResponse(w, http.StatusBadGateway, false, "Could not create a download link", nil)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	models.JSONResponse(w, http.StatusOK, true, "Download link created", map[string]string{"url": downloadURL})
}

func FileAccessHandler(w http.ResponseWriter, r *http.Request) {
	// Authenticate user
	auth_token := r.Header.Get("auth-token")
	if auth_token == "" {
		models.JSONResponse(w, http.StatusUnauthorized, false, "Please login to authenticate yourself", nil)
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
	if err := json.NewDecoder(r.Body).Decode(&accessToBeProvided); err != nil {
		models.JSONResponse(w, http.StatusBadRequest, false, "Invalid request body", nil)
		return
	}
	recipientEmail := strings.TrimSpace(accessToBeProvided.AccessNeededUserMail)
	if recipientEmail == "" || accessToBeProvided.FileId <= 0 {
		models.JSONResponse(w, http.StatusBadRequest, false, "A recipient and valid file ID are required", nil)
		return
	}

	result, err := database.DbConfig.DB.ExecContext(r.Context(), queries.FileAccessQuery(), recipientEmail, userMail, accessToBeProvided.FileId)
	if err != nil {
		log.Printf("Grant file access: %v", err)
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Error adding file access",
			nil,
		)
		return
	}
	affected, err := result.RowsAffected()
	if err != nil {
		log.Printf("Read file access result: %v", err)
		models.JSONResponse(w, http.StatusInternalServerError, false, "Could not confirm file access", nil)
		return
	}
	if affected == 0 {
		models.JSONResponse(w, http.StatusNotFound, false, "File or recipient unavailable", nil)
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
		models.JSONResponse(w, http.StatusUnauthorized, false, "Please login to authenticate yourself", nil)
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

	var request models.FileDeleteDetails
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Id <= 0 {
		models.JSONResponse(w, http.StatusBadRequest, false, "A valid file ID is required", nil)
		return
	}
	var fileDetails models.PartialUserFileDetails
	err = database.DbConfig.DB.QueryRowContext(r.Context(), queries.CheckFileExist(), userId, request.Id).Scan(&fileDetails.ID, &fileDetails.FileName, &fileDetails.FileLocation)
	if errors.Is(err, sql.ErrNoRows) {
		models.JSONResponse(w, http.StatusNotFound, false, "Requested file doesn't exist", nil)
		return
	}
	if err != nil {
		log.Printf("Look up file for deletion: %v", err)
		models.JSONResponse(w, http.StatusInternalServerError, false, "Could not look up the file", nil)
		return
	}
	err = maincontroller.DeleteFile(fileDetails)
	if err != nil {
		models.JSONResponse(w, http.StatusBadGateway, false, "Error deleting the file", nil)
		return
	}

	_, err = database.DbConfig.DB.ExecContext(r.Context(), queries.RemoveFileEntry(), fileDetails.ID, userId)
	if err != nil {
		models.JSONResponse(w, http.StatusInternalServerError, false, "Could not remove file metadata. Please retry.", nil)
		return
	}

	models.JSONResponse(w, http.StatusOK, true, "File deleted successfully!", nil)
}
