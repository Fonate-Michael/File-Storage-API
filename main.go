package main

import (
	"app/db"
	"app/routes"
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	fmt.Println("Welcome to my file sharing api hehehe")

	db.ConnectToDB()

	router := gin.Default()
	routes.RegisteredRoutes(router)
	router.Run(":8000")

}
