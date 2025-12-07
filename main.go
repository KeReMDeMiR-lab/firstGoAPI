package main

import (
	"net/http"
	"log"
)

type Middleware func(http.HandlerFunc) http.HandlerFunc

var middlewares = []Middleware{
	TokenAuthMiddleware,
}

func main(){

	var handler http.HandlerFunc = HandleClientProfile
	for _, middleware := range middlewares{
		handler = middleware(handler)
	}
	
	http.HandleFunc("/users/profile", handler)

	log.Println("Server is running on Port: 8080")
	http.ListenAndServe(":8080", nil)
}