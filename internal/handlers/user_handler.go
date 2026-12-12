package handlers

import (
	"net/http"
	"strconv"

	"gin-crud/internal/store"

	"github.com/gin-gonic/gin"
)

type UserRequest struct {
	Name string `json:"name" binding:"required"`
	Age  int    `json:"age" binding:"required"`
}

type UserHandler struct {
	Store *store.UserStore
}

func NewUserHandler(s *store.UserStore) *UserHandler {
	return &UserHandler{Store: s}
}

func parseID(paramName string, c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param(paramName))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return 0, false
	}

	return id, true
}

func (h *UserHandler) GetUsers(c *gin.Context) {
	h.Store.Mu.Lock()
	defer h.Store.Mu.Unlock()

	c.JSON(http.StatusOK, h.Store.Users)
}

func (h *UserHandler) GetUserById(c *gin.Context) {
	id, ok := parseID("id", c)
	if !ok {
		return
	}

	h.Store.Mu.Lock()
	defer h.Store.Mu.Unlock()

	for _, user := range h.Store.Users {
		if user.ID == id {
			c.JSON(http.StatusOK, user)
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "User Not Found",
	})
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var request UserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	h.Store.Mu.Lock()
	defer h.Store.Mu.Unlock()

	user := store.User{
		ID:   h.Store.NextID,
		Name: request.Name,
		Age:  request.Age,
	}
	h.Store.NextID++
	h.Store.Users = append(h.Store.Users, user)

	c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, ok := parseID("id", c)
	if !ok {
		return
	}

	var request UserRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
		})
		return
	}

	h.Store.Mu.Lock()
	defer h.Store.Mu.Unlock()

	for i := range h.Store.Users {
		if h.Store.Users[i].ID == id {
			h.Store.Users[i].Name = request.Name
			h.Store.Users[i].Age = request.Age

			c.JSON(http.StatusOK, h.Store.Users[i])
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "User Not Found",
	})
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, ok := parseID("id", c)
	if !ok {
		return
	}

	h.Store.Mu.Lock()
	defer h.Store.Mu.Unlock()

	for i, user := range h.Store.Users {
		if user.ID == id {
			h.Store.Users = append(h.Store.Users[:i], h.Store.Users[i+1:]...)

			c.JSON(http.StatusOK, gin.H{
				"success": true,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "User Not Found",
	})
}
