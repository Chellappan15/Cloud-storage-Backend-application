package main

import (
	"cloud-storage/api/routes"
	firebaseStorageInitializer "cloud-storage/api/storage/firebase"
	database "cloud-storage/dbconnect"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatalf("Load configuration: %v", err)
	}
	for _, name := range []string{"JWT_SIGNING_STRING", "FIREBASE_STORAGE_BUCKET"} {
		if os.Getenv(name) == "" {
			log.Fatalf("%s must be configured", name)
		}
	}
	router := http.NewServeMux()

	routes.RegisterRoutes(router)

	router.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello, World!")
	})
	router.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	server := &http.Server{
		Addr:              ":8085",
		Handler:           withWebOrigin(router, os.Getenv("WEB_ORIGIN")),
		ReadHeaderTimeout: 5 * time.Second,
	}
	database.ConnectToDB()
	firebaseStorageInitializer.InitializeFirebaseApp()

	fmt.Println("Server is running on http://localhost:8085")
	log.Fatal(server.ListenAndServe())
}

func withWebOrigin(next http.Handler, allowedOrigin string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		if allowedOrigin != "" && r.Header.Get("Origin") == allowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Auth-Token")
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
