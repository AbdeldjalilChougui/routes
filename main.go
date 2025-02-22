package main

import (
	"net/http"
	"log"
	"fmt"
	"github.com/gorilla/mux"
)

func main () {
	fmt.Println("Serve runs")
	r := mux.NewRouter()
	r.HandleFunc("/", serveHome).Methods("GET")

	log.Fatal(http.ListenAndServe(":4000", r))
}

func serveHome (w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("<h1> Welcome to Home </h1>"))
}