package main

import (
	"fmt"
	"log"
	"net/http"
)

const port string = ":8080"

func GetDoctorsByRating(w http.ResponseWriter, r *http.Request) {
	log.Println("getting doctors..")
}

func main() {

	http.HandleFunc("/GetDoctors", GetDoctorsByRating)
	log.Println("server started on port ", port)

	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal(err)
	}
	if err != nil {
		fmt.Printf("Err %s", err)
	}
}
