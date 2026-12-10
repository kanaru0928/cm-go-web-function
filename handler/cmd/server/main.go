package main

import (
	"cm-go-web-function/packages/handler"
	"log"
	"os"
)

func main() {
	endpoint, ok := os.LookupEnv("AWS_LAMBDA_HTTP_ENDPOINT")
	if !ok {
		log.Fatal("AWS_LAMBDA_HTTP_ENDPOINT environment variable is not set")
	}

	handler.ServeHTTP(endpoint)
}
