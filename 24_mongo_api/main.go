package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/arnabpachal/mongoapi/router"
)

func main() {
	fmt.Println("MongoDb Api")
	r := router.Router()
	fmt.Println("Server is getting started...")
	log.Fatal(http.ListenAndServe(":4000", r))
	fmt.Println("Listening on port 4000")
}
