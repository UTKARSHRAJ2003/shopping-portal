package main

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	initDatabase()

	r := gin.Default()
	r.Use(cors.Default())

	// User
	r.POST("/users", createUser)
	r.GET("/users", listUsers)
	r.POST("/users/login", loginUser)

	// Items
	r.POST("/items", createItem)
	r.GET("/items", listItems)

	// Cart
	auth := r.Group("/")
	auth.Use(authMiddleware)
	{
		auth.POST("/carts", addToCart)
		auth.GET("/carts", listCarts)

		auth.POST("/orders", createOrder)
		auth.GET("/orders", listOrders)
	}

	r.Run(":8080")
}
