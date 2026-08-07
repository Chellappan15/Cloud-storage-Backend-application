package routes

import (
	fileController "cloud-storage/api/files"
	"cloud-storage/api/storage/maincontroller"
	"cloud-storage/api/users"
	"net/http"
)

func RegisterRoutes(router *http.ServeMux) {
	router.HandleFunc("POST /user/adduser", users.AddUser)
	router.HandleFunc("DELETE /user/deleteuser", users.DeleteUser)
	router.HandleFunc("POST /user/loginuser", users.LoginUser)
	router.HandleFunc("POST /user/addfolder", maincontroller.FolderCreation)
	router.HandleFunc("GET /user/files", maincontroller.FetchDetails)
	router.HandleFunc("POST /user/fileupload", fileController.FileUploadHandler)
	router.HandleFunc("POST /user/fileaccess", fileController.FileAccessHandler)
	router.HandleFunc("POST /user/deletefile", fileController.FileDeletehandler)
}
