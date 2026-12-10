package handler

import (
	"fmt"
	"log"
	"net/http"
)

func ServeHTTP(endpoint string) {
	http.HandleFunc("/", sayHello)

	log.Printf("Starting server on %s\n", endpoint)
	if err := http.ListenAndServe(endpoint, nil); err != nil {
		log.Fatal(err)
	}
}

func sayHello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, World!")

	w.Header().Set("Content-Type", "text/plain")
}
