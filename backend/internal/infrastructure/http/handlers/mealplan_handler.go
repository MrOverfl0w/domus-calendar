package handlers

import (
	"net/http"

	"domus-calendar/backend/internal/application"
	"domus-calendar/backend/internal/domain/mealplans"

	"github.com/gin-gonic/gin"
)

type MealPlanHandler struct{ service *application.MealPlanService }

func NewMealPlanHandler(s *application.MealPlanService) *MealPlanHandler {
	return &MealPlanHandler{service: s}
}

func (h *MealPlanHandler) Create(c *gin.Context) {
	var input mealplans.MealPlan
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.service.Create(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, input)
}

func (h *MealPlanHandler) List(c *gin.Context) {
	items, err := h.service.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *MealPlanHandler) Update(c *gin.Context) {
	var input mealplans.MealPlan
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	input.ID = c.Param("id")
	if err := h.service.Update(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, input)
}

func (h *MealPlanHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Param("id")); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
