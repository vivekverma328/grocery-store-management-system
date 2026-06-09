package main

import (
	"log"
	"net/http"

	"github.com/vivekverma328/grocery-store-management-system/config"
	"github.com/vivekverma328/grocery-store-management-system/database"
	"github.com/vivekverma328/grocery-store-management-system/routes"
)

func main() {
	config.LoadEnv()
	database.InitDB()

	r := routes.RegisterRoutes()

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
