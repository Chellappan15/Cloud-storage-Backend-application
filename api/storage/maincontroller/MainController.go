package maincontroller

import (
	"cloud-storage/api/models"
	firebaseStorageInitializer "cloud-storage/api/storage/firebase"
	"cloud-storage/api/users"
	database "cloud-storage/dbconnect"
	"cloud-storage/queries"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"cloud.google.com/go/storage"
)

// For file upload to firebase
func FileUpload(fileDetails models.FileDetails) (success bool, err error) {
	var userDetails models.UserDetails

	dbErr := database.DbConfig.DB.QueryRow(
		queries.UserDetailFind(),
		fileDetails.Usermail,
	).Scan(
		&userDetails.Name,
		&userDetails.Email,
		&userDetails.ID,
	)

	if dbErr != nil {
		return false, err
	}

	var cloud_object string
	if fileDetails.Path != "" {
		cloud_object = userDetails.Name + "/" + fileDetails.Path + fileDetails.FileName
	} else {
		cloud_object = userDetails.Name + "/" + fileDetails.FileName
	}
	writer := firebaseStorageInitializer.FirebaseStorageInstance.Storage.Bucket("cloud-storage-27705.firebasestorage.app").Object(cloud_object).NewWriter(context.Background())

	_, err = io.Copy(writer, *fileDetails.FileReader)
	if err != nil {
		fmt.Println("Error uploading the file: ", err)
		return false, err
	}

	done, err := UpdateDatabase(models.FileUploadDetails{
		CloudObject: cloud_object,
		UserID:      userDetails.ID,
		FileName:    fileDetails.FileName,
		FileType:    fileDetails.FileType,
		FileSize:    fileDetails.FileSize,
	})
	if done {
		fmt.Println("File uploaded successfully")
		writer.Close()
		return true, nil
	} else {
		return false, err
	}
}

// Continuation of file upload function to mysql storage
func UpdateDatabase(data models.FileUploadDetails) (bool, error) {
	url, _ := GenerateSignedURL(data.CloudObject)
	file_size := models.FileSizeMB(data.FileSize)
	_, err := database.DbConfig.DB.Exec(
		queries.FileUploadQuery(),
		data.FileName,
		data.UserID,
		data.CloudObject,
		data.FileType,
		file_size,
		url,
	)
	if err != nil {
		return false, err
	}
	return true, nil
}

// Function to get a SignedURL
func GenerateSignedURL(cloud_object string) (string, string) {
	// ctx := context.Background()
	url, err := firebaseStorageInitializer.FirebaseStorageInstance.Storage.Bucket("cloud-storage-27705.firebasestorage.app").SignedURL(
		cloud_object,
		&storage.SignedURLOptions{
			Scheme:  storage.SigningSchemeV4,
			Method:  "GET",
			Expires: time.Now().Add(60 * time.Minute),
		},
	)
	if err != nil {
		return "", "Error creating a url"
	}
	return url, ""
}

// Function to delete a file from firebase
func DeleteFile(details models.PartialUserFileDetails) error {
	err := firebaseStorageInitializer.FirebaseStorageInstance.Storage.Bucket("cloud-storage-27705.firebasestorage.app").Object(details.FileLocation).Delete(context.Background())
	if err != nil {
		return err
	}
	return nil
}

// Function for folder creation in both mysql and firebase
func FolderCreation(w http.ResponseWriter, r *http.Request) {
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

	// Folder creation
	type Folder struct {
		Foldername string `json:"foldername"`
	}

	var folderName Folder

	if err := json.NewDecoder(r.Body).Decode(&folderName); err != nil {
		models.JSONResponse(
			w,
			http.StatusBadRequest,
			false,
			"Invalid request body",
			nil,
		)
		return
	}

	if folderName.Foldername == "" {
		models.JSONResponse(
			w,
			http.StatusBadRequest,
			false,
			"Folder name is required",
			nil,
		)
		return
	}

	var folderID int
	err := database.DbConfig.DB.QueryRow(
		queries.FolderPresentCheckQuery(),
		userMail,
		folderName.Foldername,
	).Scan(&folderID)

	if err == nil {
		models.JSONResponse(
			w,
			http.StatusConflict,
			false,
			"A folder with this name already exists",
			nil,
		)
		return
	}

	if err != sql.ErrNoRows {
		log.Println("Error checking folder:", err)
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Failed to verify folder",
			nil,
		)
		return
	}

	var userDetails models.UserDetails
	err = database.DbConfig.DB.QueryRow(
		queries.UserDetailFind(),
		userMail,
	).Scan(
		&userDetails.Name,
		&userDetails.Email,
		&userDetails.ID,
	)

	if err != nil {
		log.Println("Error fetching user details:", err)
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Failed to retrieve user details",
			nil,
		)
		return
	}

	_, err = database.DbConfig.DB.Exec(
		queries.FolderCreationQuery(),
		folderName.Foldername,
		userDetails.ID,
	)

	if err != nil {
		log.Println("Error creating folder:", err)
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Failed to create folder",
			nil,
		)
		return
	}

	models.JSONResponse(
		w,
		http.StatusCreated,
		true,
		"Folder created successfully",
		nil,
	)
}

func FetchDetails(w http.ResponseWriter, r *http.Request) {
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

	// Get user id
	var id int
	var password string
	err := database.DbConfig.DB.QueryRow(queries.UserFind(), userMail).Scan(&id, &password)
	if err != nil {
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Failed to fetch user details",
			nil,
		)
		return
	}

	// Files list of the user
	var fileDetails []models.UserFilesDetails
	rows, err := database.DbConfig.DB.Query(queries.UserFiles(), id)
	if err != nil {
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Failed to fetch files",
			nil,
		)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var entry models.UserFilesDetails
		if err := rows.Scan(&entry.ID, &entry.UploadedDate, &entry.FileName, &entry.Filelocation, &entry.FileType, &entry.FileSize); err != nil {
			models.JSONResponse(
				w,
				http.StatusInternalServerError,
				false,
				"Failed to process file data",
				nil,
			)
			return
		}
		fileDetails = append(fileDetails, entry)
	}
	if err := rows.Err(); err != nil {
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Failed to retrieve files",
			nil,
		)
		return
	}

	// Folder list of the user
	var folderDetails []models.UserFolderDetails
	folderRows, err := database.DbConfig.DB.Query(queries.UserFolders(), id)
	if err != nil {
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Failed to fetch folders",
			nil,
		)
		return
	}
	defer folderRows.Close()

	for folderRows.Next() {
		var entry models.UserFolderDetails
		if err := folderRows.Scan(&entry.Id, &entry.FolderName); err != nil {
			models.JSONResponse(
				w,
				http.StatusInternalServerError,
				false,
				"Failed to process folder data",
				nil,
			)
			return
		}
		folderDetails = append(folderDetails, entry)
	}
	if err := folderRows.Err(); err != nil {
		models.JSONResponse(
			w,
			http.StatusInternalServerError,
			false,
			"Failed to retrieve folders",
			nil,
		)
		return
	}

	// Debug logging (optional)
	// fmt.Printf("Files: %+v\nFolders: %+v\n", fileDetails, folderDetails)

	// Encode response
	models.JSONResponse(
		w,
		http.StatusOK,
		true,
		"Files and folders retrieved successfully",
		models.FilesAndFolders{
			Files:   fileDetails,
			Folders: folderDetails,
		},
	)
}
