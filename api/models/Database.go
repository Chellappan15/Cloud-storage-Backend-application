package models

import (
	"fmt"
)

type FileUploadDetails struct {
	CloudObject string
	UserID      int
	FileName    string
	FileType    string
	FileSize    any
}

type UserFilesDetails struct {
	ID           int    `json:"id"`
	UploadedDate string `json:"uploaded_date"`
	FileName     string `json:"file_name"`
	Filelocation string `json:"file_location"`
	FileType     string `json:"file_type"`
	FileSize     string `json:"file_size"`
}

type UserFolderDetails struct {
	Id         int    `json:"id"`
	FolderName string `json:"folderName"`
}

type FileDeleteDetails struct {
	Id int `json:"file_id"`
}

type PartialUserFileDetails struct {
	ID           int
	FileName     string
	FileLocation string
}

type FilesAndFolders struct {
	Files   []UserFilesDetails  `json:"files"`
	Folders []UserFolderDetails `json:"folders"`
}

func FileSizeMB(sizeBytes any) string {
	size := sizeBytes.(int64)
	const bytesInMB = 1024 * 1024
	return fmt.Sprintf("%.2f", float64(size)/float64(bytesInMB))
}
