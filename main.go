package main

import (
	"fmt"
	"net/http"
	"url-shortner/handlers"
)

func main() {
	fmt.Println("Hello from my app")

	app:=handlers.NewApp()


	mux:=http.NewServeMux()

	mux.HandleFunc("POST /shorten",app.ShortenURL)
	mux.HandleFunc("GET /{code}",app.GetURLFromCode)
	mux.HandleFunc("GET /stats/{code}",app.GetVisits)

	http.ListenAndServe(":80",mux)
}