package main

import (
	"context"
	"fmt"
	"friendgarten-go/internal/features/message"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"net/http"
)

type Product struct {
	gorm.Model
	Code  string
	Price uint
}

/*
*
https://gorm.io/docs/migration.html#Auto-Migration
*/
func autoMigrateIsThisSafeInProd(db *gorm.DB) {
	// provide the models you want to migrate
	db.AutoMigrate(&message.Msg{})
}

func main() {
	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=friendgardendb sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	ctx := context.Background()
	autoMigrateIsThisSafeInProd(db)
	err = gorm.G[Product](db).Create(ctx, &Product{Code: "D42", Price: 100})
	// Create
	err = gorm.G[Product](db).Create(ctx, &Product{Code: "D42", Price: 100})

	// Read
	first, err := gorm.G[Product](db).Where("id = ?", 1).First(ctx) // find product with integer primary key
	fmt.Println(first)
	//_, err = gorm.G[Product](db).Where("code = ?", "D42").Find(ctx) // find product with code D42

	//// Update - update product's price to 200
	//err, _ = gorm.G[Product](db).Where("id = ?", product.ID).Update(ctx, "Price", 200)
	//// Update - update multiple fields
	//err, _ = gorm.G[Product](db).Where("id = ?", product.ID).Updates(ctx, map[string]interface{}{"Price": 200, "Code": "F42"})
	router := gin.Default()
	router.GET("/health-check", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Service is up.",
		})
	})

	pingController := message.NewController(db)
	pingController.RegisterRoutes(router)
	router.Run(":8080")
}
