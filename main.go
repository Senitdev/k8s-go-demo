package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	appName := os.Getenv("APP_NAME")
	appEnv := os.Getenv("APP_ENV")
	port := os.Getenv("PORT")
	version := os.Getenv("APP_VERSION")
	auteur := os.Getenv("APP_AUTHOR")

	if port == "" {
		port = "8081"
	}
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		fmt.Fprintf(w, "Application: %s\n", appName)
		fmt.Fprintf(w, "Version: %s\n", version)
		fmt.Fprintf(w, "Auteur: %s\n", auteur)
		fmt.Fprintf(w, "Environment: %s\n", appEnv)
		fmt.Fprintln(w, "Hello Kubernetes from Go!")
	})
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Ok")
	})
	http.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintln(w, "ERROR")
		//fmt.Fprintf(w, "READY")
	})
	fmt.Printf("%s  running on %s:\n", appName, port)
	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		panic(err)
	}
}
