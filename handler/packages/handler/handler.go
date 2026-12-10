package handler

import (
	"fmt"
	"log"
	"net/http"
)

func ServeHTTP() {
	http.HandleFunc("/", sayHello)

	log.Println("Starting server on :3000")
	if err := http.ListenAndServe(":3000", nil); err != nil {
		log.Fatal(err)
	}
}

func sayHello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
	w.Header().Set("Content-Type", "text/plain")
}
