package app

import (
	"log"
	"net/http"
)

const port = ":8000"

func StartApplication() {
	// define routes
	http.HandleFunc("/greet", Greet)
	http.HandleFunc("/customers", GetAllCustomer)

	//starting the server
	log.Println((http.ListenAndServe(port, nil)))
}
