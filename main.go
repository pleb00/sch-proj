package main

import "go-rest-api/routes"

func main() {
	router := routes.SetupRouter()
	router.Run("localhost:8080")
}
