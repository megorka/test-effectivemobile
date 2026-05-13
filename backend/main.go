package main

import (
	"log"
	"net/http"
)

func main() {

	http.HandleFunc("/", basicHandler)

	log.Println("Starting server at port 8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func basicHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Hello from Effective Mobile!"))
}
