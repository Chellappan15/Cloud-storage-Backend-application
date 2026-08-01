package firebaseStorageInitializer

import (
	"cloud-storage/api/models"
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/storage"
	firebase "firebase.google.com/go"
	"google.golang.org/api/option"
)

var FirebaseStorageInstance *models.FirebaseStorage

func InitializeFirebaseApp() (*firebase.App, *storage.Client, error) {
	fmt.Println("Initializing Firebase App...")
	opt := option.WithCredentialsFile("cloud-storage-27705-firebase-adminsdk-fbsvc-890e9773b1.json")
	firebaseApp, err := firebase.NewApp(context.Background(), nil, opt)
	if err != nil {
		log.Fatalf("error initializing app: %v\n", err)
	}

	storage, err := storage.NewClient(context.Background(), opt)
	if err != nil {
		log.Fatalf("error initializing storage: %v\n", err)
	}

	FirebaseStorageInstance = &models.FirebaseStorage{
		FirebaseApp: firebaseApp,
		Storage:     storage,
	}

	fmt.Println("Firebase App initialized successfully.")
	return firebaseApp, storage, nil
}
