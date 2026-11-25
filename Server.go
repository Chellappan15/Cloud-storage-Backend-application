package main

import (
	"cloud-storage/api/routes"
	firebaseStorageInitializer "cloud-storage/api/storage/firebase"
	database "cloud-storage/dbconnect"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatalf("Load configuration: %v", err)
	}
	if os.Getenv("JWT_SIGNING_STRING") == "" {
		log.Fatal("JWT_SIGNING_STRING must be configured")
	}
	router := http.NewServeMux()

	routes.RegisterRoutes(router)

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World!")
	})

	server := &http.Server{
		Addr:    ":8085",
		Handler: router,
	}
	database.ConnectToDB()
	firebaseStorageInitializer.InitializeFirebaseApp()

	fmt.Println("Server is running on http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
