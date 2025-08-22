package controllers

import (
	"crud-app/models"
	"net/http"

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
	err2 := config.db.query(query, item.Name, item.Description, item.Price).Scan(&item.ID)
	if err2 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create item"})
		return
	}
	c.JSON(http.StatusCreated, item)

}
