package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func randToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func getUser(c *gin.Context) User {
	u, _ := c.Get("user")
	return u.(User)
}

/* ------------- USERS ------------- */

func createUser(c *gin.Context) {
	var req User
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, err.Error())
		return
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)

	user := User{
		Username:  req.Username,
		Password:  string(hash),
		CreatedAt: time.Now(),
	}

	db.Create(&user)
	c.JSON(200, user)
}

func listUsers(c *gin.Context) {
	var users []User
	db.Find(&users)
	c.JSON(200, users)
}

func loginUser(c *gin.Context) {
	var req User
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, err.Error())
		return
	}

	var user User
	if err := db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		c.JSON(401, gin.H{"error": "invalid credentials"})
		return
	}

	user.Token = randToken()
	db.Save(&user)

	c.JSON(200, gin.H{"token": user.Token, "user_id": user.ID})
}

/* ------------- ITEMS ------------- */

func createItem(c *gin.Context) {
	var req Item
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, err.Error())
		return
	}
	req.CreatedAt = time.Now()
	db.Create(&req)
	c.JSON(200, req)
}

func listItems(c *gin.Context) {
	var items []Item
	db.Find(&items)
	c.JSON(200, items)
}

/* ------------- CART ------------- */

func addToCart(c *gin.Context) {
	user := getUser(c)

	var req struct {
		ItemID uint `json:"item_id"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, err.Error())
		return
	}

	var cart Cart
	if err := db.Where("user_id = ?", user.ID).First(&cart).Error; err != nil {
		cart = Cart{
			UserID:    user.ID,
			Name:      "User Cart",
			Status:    "active",
			CreatedAt: time.Now(),
		}
		db.Create(&cart)
	}

	ci := CartItem{CartID: cart.ID, ItemID: req.ItemID}
	db.Create(&ci)

	c.JSON(200, gin.H{"cart_id": cart.ID})
}

func listCarts(c *gin.Context) {
	var carts []Cart
	db.Preload("Items").Find(&carts)
	c.JSON(200, carts)
}

/* ------------- ORDERS ------------- */

func createOrder(c *gin.Context) {
	user := getUser(c)

	var req struct {
		CartID uint `json:"cart_id"`
	}

	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, err.Error())
		return
	}

	var cart Cart
	if err := db.Where("id = ? AND user_id = ?", req.CartID, user.ID).First(&cart).Error; err != nil {
		c.JSON(400, gin.H{"error": "cart not found"})
		return
	}

	order := Order{
		UserID:    user.ID,
		CartID:    cart.ID,
		CreatedAt: time.Now(),
	}

	db.Create(&order)
	c.JSON(200, gin.H{"order_id": order.ID})
}

func listOrders(c *gin.Context) {
	user := getUser(c)
	var orders []Order
	db.Where("user_id = ?", user.ID).Find(&orders)
	c.JSON(200, orders)
}
