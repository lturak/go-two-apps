package main

import (
	"fmt"
	"log"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, World from App1!")
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handler)

	addr := ":8080"
	log.Printf("App1 listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
