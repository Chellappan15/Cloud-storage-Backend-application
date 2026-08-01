package interfaces

import "cloud-storage/api/models"

type DatabaseUpdater interface {
	UpdateDatabase(data models.FileUploadDetails) (bool, error)
}
