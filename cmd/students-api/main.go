package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/dhruvbansalll/students-api/internal/config"
)

func main() {
	fmt.Println("Hi welcome to students API")
	//initialise config
	cfg := config.MustLoad()
	//setup database
	//setup router
	router := http.NewServeMux()
	router.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hi wekcome to students API"))
	})
	//setup server
	server := http.Server{
		Addr : cfg.Address,
		Handler : router,
	}

	err := server.ListenAndServe()

	if err!=nil {
		log.Fatal("Failed to start the server.")
	}

	fmt.Println("Server started")
}
