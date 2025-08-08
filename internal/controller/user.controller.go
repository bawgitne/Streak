package controller

import (
	"net/http"

	"github.com/bawgitne/Streak/internal/service"
	"github.com/gin-gonic/gin"
)

type UserController struct {
	userService service.UserService
}

func NewUserController() *UserController {
	return &UserController{userService: service.NewUserService()}
}


//tu client gui ve authorization_code
type facebookAuthRequest struct {
	Code string `json:"code" binding:"required"`
}

func (uc *UserController) FacebookAuthCallback(c *gin.Context) {
	var req facebookAuthRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: code is required."})
		return
	}

	token, err := uc.userService.AuthenticateWithFacebook(req.Code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":   token,
		"message": "Authentication successful.",
	})
}