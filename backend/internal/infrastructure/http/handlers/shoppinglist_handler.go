package handlers

import (
	"net/http"

	"domus-calendar/backend/internal/application"
	"domus-calendar/backend/internal/domain/shoppinglist"

	"github.com/gin-gonic/gin"
)

type ShoppingListHandler struct{ service *application.ShoppingListService }

func NewShoppingListHandler(s *application.ShoppingListService) *ShoppingListHandler {
	return &ShoppingListHandler{service: s}
}

func (h *ShoppingListHandler) Create(c *gin.Context) {
	var input shoppinglist.ShoppingList
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Create(&input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, input)
}

func (h *ShoppingListHandler) List(c *gin.Context) {
	items, err := h.service.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *ShoppingListHandler) Update(c *gin.Context) {
	var input shoppinglist.ShoppingList
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	input.ID = c.Param("id")
	if err := h.service.Update(&input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, input)
}

func (h *ShoppingListHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ShoppingListHandler) AutoPopulate(c *gin.Context) {
	list, err := h.service.AutoPopulateOutOfStock()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, list)
}