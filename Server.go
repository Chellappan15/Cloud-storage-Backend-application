package main

import (
	"cloud-storage/api/routes"
	firebaseStorageInitializer "cloud-storage/api/storage/firebase"
	database "cloud-storage/dbconnect"
	"fmt"
	"log"
	"net/http"
)

func main() {
	router := http.NewServeMux()

	routes.RegisterRoutes(router)

	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World!")
	})

	server := &http.Server{
		Addr:    ":8081",
		Handler: router,
	}
	database.ConnectToDB()
	firebaseStorageInitializer.InitializeFirebaseApp()

	fmt.Println("Server is running on http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
