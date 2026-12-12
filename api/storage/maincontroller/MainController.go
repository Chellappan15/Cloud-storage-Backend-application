package maincontroller

import (
	"cloud-storage/api/models"
	firebaseStorageInitializer "cloud-storage/api/storage/firebase"
	"cloud-storage/api/users"
	database "cloud-storage/dbconnect"
	"cloud-storage/queries"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"github.com/go-sql-driver/mysql"
)

func FileUpload(fileDetails models.FileDetails) (bool, error) {
	var userDetails models.UserDetails
	if err := database.DbConfig.DB.QueryRow(
		queries.UserDetailFind(),
		fileDetails.Usermail,
	).Scan(&userDetails.Name, &userDetails.Email, &userDetails.ID); err != nil {
		return false, fmt.Errorf("look up upload owner: %w", err)
	}

	objectKey := fmt.Sprintf("users/%d/%s", userDetails.ID, rand.Text())
	bucket := firebaseStorageInitializer.FirebaseStorageInstance.Bucket
	object := bucket.Object(objectKey)

	uploadContext, cancelUpload := context.WithCancel(context.Background())
	defer cancelUpload()
	writer := object.If(storage.Conditions{DoesNotExist: true}).NewWriter(uploadContext)
	if _, err := io.Copy(writer, *fileDetails.FileReader); err != nil {
		return false, fmt.Errorf("write upload %q: %w", objectKey, err)
	}
	if err := writer.Close(); err != nil {
		return false, fmt.Errorf("finalize upload %q: %w", objectKey, err)
	}

	_, insertErr := UpdateDatabase(models.FileUploadDetails{
		CloudObject: objectKey,
		UserID:      userDetails.ID,
		FileName:    fileDetails.FileName,
		FileType:    fileDetails.FileType,
		FileSize:    fileDetails.FileSize,
	})
	if insertErr == nil {
		return true, nil
	}

	recoveryContext, cancelRecovery := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelRecovery()
	var storedFile models.PartialUserFileDetails
	readErr := database.DbConfig.DB.QueryRowContext(
		recoveryContext, queries.CheckFileExistUsingFilePath(), userDetails.ID, objectKey,
	).Scan(&storedFile.ID, &storedFile.FileName, &storedFile.FileLocation)
	if readErr == nil {
		return true, nil
	}

	uploadErr := fmt.Errorf("save metadata for %q: %w", objectKey, insertErr)
	if !errors.Is(readErr, sql.ErrNoRows) {
		uploadErr = errors.Join(uploadErr, fmt.Errorf("check saved metadata: %w", readErr))
	}

	// MySQL data and integrity errors explicitly reject the insert.
	var serverError *mysql.MySQLError
	if errors.Is(readErr, sql.ErrNoRows) && errors.As(insertErr, &serverError) {
		stateClass := string(serverError.SQLState[:2])
		if stateClass == "22" || stateClass == "23" {
			deleteErr := object.If(storage.Conditions{GenerationMatch: writer.Attrs().Generation}).Delete(recoveryContext)
			if deleteErr == nil || errors.Is(deleteErr, storage.ErrObjectNotExist) {
				return false, uploadErr
			}
			uploadErr = errors.Join(uploadErr, fmt.Errorf("delete orphaned object: %w", deleteErr))
		}
	}

	// Give the queue insert its own deadline even if the lookup or delete timed out.
	queueContext, cancelQueue := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelQueue()
	if _, err := database.DbConfig.DB.ExecContext(queueContext, queries.AddToCleanup(), userDetails.ID, objectKey); err != nil {
		return false, errors.Join(uploadErr, fmt.Errorf("queue cleanup for user %d, object %q: %w", userDetails.ID, objectKey, err))
	}
	return false, uploadErr
}

// Continuation of file upload function to mysql storage
func UpdateDatabase(data models.FileUploadDetails) (bool, error) {
	file_size := models.FileSizeMB(data.FileSize)
	_, err := database.DbConfig.DB.Exec(
		queries.FileUploadQuery(),
		data.FileName,
		data.UserID,
		data.CloudObject,
		data.FileType,
		file_size,
		"", // Keep the existing schema compatible. Download URLs are generated on demand.
	)
	if err != nil {
		return false, err
	}
	return true, nil
}

func GenerateDownloadURL(file models.PartialUserFileDetails) (string, error) {
	filename := strings.NewReplacer("\r", "_", "\n", "_").Replace(file.FileName)
	return firebaseStorageInitializer.FirebaseStorageInstance.Bucket.SignedURL(
		file.FileLocation,
		&storage.SignedURLOptions{
			Scheme:  storage.SigningSchemeV4,
			Method:  "GET",
			Expires: time.Now().Add(5 * time.Minute),
			QueryParameters: url.Values{
				"response-content-disposition": {mime.FormatMediaType("attachment", map[string]string{"filename": filename})},
			},
		},
	)
}

// Function to delete a file from firebase
func DeleteFile(details models.PartialUserFileDetails) error {
	err := firebaseStorageInitializer.FirebaseStorageInstance.Bucket.Object(details.FileLocation).Delete(context.Background())
	if errors.Is(err, storage.ErrObjectNotExist) {
		return nil
	}
	return err
}

// Function for folder creation in both mysql and firebase
func FolderCreation(w http.ResponseWriter, r *http.Request) {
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
	fileDetails := []models.UserFilesDetails{}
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
	folderDetails := []models.UserFolderDetails{}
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
