package handlers

import (
	"errors"
	"net/http"

	"family-restaurant-golang/internal/modules/models"
	"family-restaurant-golang/internal/modules/repositories"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ItemHandler struct {
	Repo         *repositories.ItemRepository
	CategoryRepo *repositories.CategoryRepository
}

func NewItemHandler(repo *repositories.ItemRepository, categoryRepo *repositories.CategoryRepository) *ItemHandler {
	return &ItemHandler{Repo: repo, CategoryRepo: categoryRepo}
}

// VALIDATE
func validateItem(item *models.Item) string {

	if item.Price < 0 {
		return "Price cannot be negative"
	}

	if item.Category.IsZero() {
		return "Category is required"
	}

	if !item.Status.IsValid() {
		return "Invalid item status"
	}

	return ""
}

// CREATE
func (h *ItemHandler) Create(c *gin.Context) {
	ctx := c.Request.Context()

	var item models.Item

	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data"})
		return
	}

	if message := validateItem(&item); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	// Check category
	if _, err := h.CategoryRepo.GetByID(ctx, item.Category); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Category not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Check category failed"})
		}
		return
	}

	item.ID = primitive.NewObjectID()

	if err := h.Repo.Create(ctx, &item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Create failed"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Item created successfully",
		"data":    item,
	})
}

// GET ALL
func (h *ItemHandler) GetAll(c *gin.Context) {
	items, err := h.Repo.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Get items failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": items})
}

// GET BY ID
func (h *ItemHandler) GetByID(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	item, err := h.Repo.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Get item failed"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": item})
}

// UPDATE
func (h *ItemHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()

	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	var item models.Item

	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid data"})
		return
	}

	if message := validateItem(&item); message != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": message})
		return
	}

	// Check category
	if _, err := h.CategoryRepo.GetByID(ctx, item.Category); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Category not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Check category failed"})
		}
		return
	}

	item.ID = id

	if err := h.Repo.Update(ctx, id, &item); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Item updated successfully",
		"data":    item,
	})
}

// DELETE
func (h *ItemHandler) Delete(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}

	if err := h.Repo.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Delete failed"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Item deleted successfully"})
}
