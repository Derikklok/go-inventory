package inventory

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	Service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{Service: service}
}

func (c *Controller) CreateItem(ctx *gin.Context) {
	var item InventoryItem
	if err := ctx.ShouldBindJSON(&item); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := c.Service.CreateItem(&item); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create item"})
		return
	}

	ctx.JSON(http.StatusCreated, item)
}

func (c *Controller) GetItems(ctx *gin.Context) {
	var items []InventoryItem
	c.Service.GetAllItems(&items)
	ctx.JSON(http.StatusOK, items)
}

func (c *Controller) GetItem(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	var item InventoryItem

	if err := c.Service.GetItemByID(uint(id), &item); err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) UpdateItem(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	var item InventoryItem

	if err := c.Service.GetItemByID(uint(id), &item); err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	ctx.ShouldBindJSON(&item)
	c.Service.UpdateItem(&item)
	ctx.JSON(http.StatusOK, item)
}

func (c *Controller) DeleteItem(ctx *gin.Context) {
	id, _ := strconv.Atoi(ctx.Param("id"))
	c.Service.DeleteItem(uint(id))
	ctx.JSON(http.StatusOK, gin.H{"message": "Item deleted"})
}
