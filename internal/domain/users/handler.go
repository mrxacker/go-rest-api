package users

import (
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/users", h.GetUsers)
	router.POST("/users", h.CreateUser)
}

func (h *Handler) GetUsers(c *gin.Context) {

	users := h.service.GetAllUsers()

	res := make([]UserResponseDTO, len(users))
	for ind, user := range users {
		res[ind] = UserResponseDTO{
			ID:   user.ID,
			Name: user.Name,
		}
	}

	c.JSON(200, UsersListResponseDTO{Users: res})
}

func (h *Handler) CreateUser(c *gin.Context) {
	var dto CreateUserDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	userID := h.service.CreateUser(dto.Name)

	c.JSON(201, CreateUserResponseDTO{
		ID: userID,
	})
}
