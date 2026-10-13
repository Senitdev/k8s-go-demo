package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"
)

func main() {
	appName := os.Getenv("APP_NAME")
	appEnv := os.Getenv("APP_ENV")
	port := os.Getenv("PORT")
	version := os.Getenv("APP_VERSION")
	auteur := os.Getenv("APP_AUTHOR")
	// Initialise un logger JSON qui écrit sur la sortie standard
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	slog.Info("Application demarré")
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
		fmt.Fprintln(w, "ERROR d'endpoint")
		slog.Error("Erreur de connexion", "composant", "Base de donnees", "Erreur", "Connexion refusee")
	})
	http.HandleFunc("/cpu", func(w http.ResponseWriter, r *http.Request) {
		total := 0
		for i := 0; i < 5000000; i++ {
			total += i * i
		}
		fmt.Fprintln(w, total)
	})
	http.HandleFunc("/worker", func(w http.ResponseWriter, r *http.Request) {
		numWorkers := 40
		ch := make(chan string, numWorkers)
		var wg sync.WaitGroup
		wg.Add(numWorkers)
		for i := 0; i < numWorkers; i++ {
			go worker(i, ch, &wg)
		}
		wg.Wait()
		close(ch)
		for msg := range ch {
			fmt.Fprintln(w, msg)
		}
	})

	fmt.Printf("%s  running on %s:\n", appName, port)
	err := http.ListenAndServe(":8081", nil)
	if err != nil {
		panic(err)
	}
}
func worker(id int, ch chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	time.Sleep(30 * time.Second)
	ch <- fmt.Sprintf("%d est deja traite ", id)
}
