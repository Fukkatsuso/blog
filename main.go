package main

import (
	"log"
	"net/http"
	"os"
)

func staticFileHandler(w http.ResponseWriter, r *http.Request) {
	if _, err := os.Stat("public/" + r.URL.Path); os.IsNotExist(err) {
		notFound(w)
	} else {
		http.ServeFile(w, r, "public/"+r.URL.Path)
	}
}

// http.ServeFile はステータス 200 で返すため、404 ページは自前で書き込む
func notFound(w http.ResponseWriter) {
	body, err := os.ReadFile("public/404.html")
	if err != nil {
		log.Printf("Failed to read 404 page: %v", err)
		http.Error(w, "404 page not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	w.Write(body)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
		log.Printf("Defaulting to port %s", port)
	}

	http.HandleFunc("/", staticFileHandler)

	log.Printf("Listening on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatal(err)
	}
}
