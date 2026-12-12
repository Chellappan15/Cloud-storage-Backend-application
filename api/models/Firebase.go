package models

import (
	"io"

	"cloud.google.com/go/storage"
	firebase "firebase.google.com/go"
)

type FirebaseStorage struct {
	FirebaseApp *firebase.App
	Storage     *storage.Client
	Bucket      *storage.BucketHandle
}

type FileDetails struct {
	FileReader    *io.Reader
	FileName      string
	FileExtension string
	Usermail      string
	Path          string
	FileType      string
	FileSize      any
}

type UserDetails struct {
	Name  string
	Email string
	ID    int
}

type FolderCreationDetails struct {
	UserName   string
	FolderName string
}
