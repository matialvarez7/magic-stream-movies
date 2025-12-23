package main

import (
	"fmt"

	controllers "github.com/matialvarez7/magic-stream-movies/server/magic-stream-movies-server/controllers"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	router.GET("/hello", func(c *gin.Context) {
		c.String(200, "Hello, MagicStreamMOvies!")
	})

	router.GET("/movies", controllers.GetMovies())

	if err := router.Run(":8080"); err != nil {
		fmt.Println("failed to start server: ", err)
	}
}
