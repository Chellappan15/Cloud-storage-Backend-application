package firebaseStorageInitializer

import (
	"cloud-storage/api/models"
	"context"
	"fmt"
	"log"
	"os"

	"cloud.google.com/go/storage"
	firebase "firebase.google.com/go"
)

var FirebaseStorageInstance *models.FirebaseStorage

func InitializeFirebaseApp() (*firebase.App, *storage.Client, error) {
	fmt.Println("Initializing Firebase App...")
	firebaseApp, err := firebase.NewApp(context.Background(), nil)
	if err != nil {
		log.Fatalf("error initializing app: %v\n", err)
	}

	storageClient, err := storage.NewClient(context.Background())
	if err != nil {
		log.Fatalf("error initializing storage: %v\n", err)
	}

	FirebaseStorageInstance = &models.FirebaseStorage{
		FirebaseApp: firebaseApp,
		Storage:     storageClient,
		Bucket:      storageClient.Bucket(os.Getenv("FIREBASE_STORAGE_BUCKET")),
	}

	fmt.Println("Firebase App initialized successfully.")
	return firebaseApp, storageClient, nil
}
