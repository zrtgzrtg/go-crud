package controllers

import (
	"fmt"
	"net/http"

	"github.com/zrtgzrtg/go-crud/config"
	"github.com/zrtgzrtg/go-crud/models"

	"github.com/gin-gonic/gin"
)

func CreateItem(c *gin.Context) {
	var item models.Item
	err := c.ShouldBindJSON(&item)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	query := "INSERT INTO items (name, description, price) VALUES ($1, $2, $3) RETURNING id"
	err2 := config.DB.QueryRow(query, item.Name, item.Description, item.Price).Scan(&item.ID)
	if err2 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create item", "err": fmt.Sprintf("%s", err2)})
		return
	}
	c.JSON(http.StatusCreated, item)

}

func GetItems(c *gin.Context) {
	query := "SELECT * FROM items"

	rows, err := config.DB.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get all items", "err": fmt.Sprintf("%s", err)})
	}
	defer rows.Close()

	var items []models.Item

	for rows.Next() {
		var item models.Item

		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed rows scan", "err": fmt.Sprintf("%s", err)})
			return
		}
		items = append(items, item)
	}
	c.JSON(http.StatusOK, items)

}
