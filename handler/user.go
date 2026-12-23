package handler

import (
	"errors"
	"fundraising-web/auth"
	"fundraising-web/helper"
	"fundraising-web/user"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type userHandler struct {
	userService user.Service
	authService auth.Service
}

func NewUserHandler(u user.Service, a auth.Service) *userHandler { return &userHandler{u, a} }
func userError(c *gin.Context, code int, message string, data interface{}) {
	c.JSON(code, helper.APIresponse(message, code, "error", data))
}
func (h *userHandler) RegisterUser(c *gin.Context) {
	var input user.RegisterUserInput
	if err := c.ShouldBindJSON(&input); err != nil {
		userError(c, 422, "Invalid registration", helper.FormatValidationError(err))
		return
	}
	row, err := h.userService.RegisterUser(input)
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) || errors.Is(err, user.ErrDuplicate) {
			userError(c, 409, "Email already registered", nil)
		} else {
			userError(c, 400, "Registration failed", nil)
		}
		return
	}
	token, err := h.authService.GenerateToken(row.ID)
	if err != nil {
		userError(c, 500, "Registration token unavailable", nil)
		return
	}
	c.JSON(201, helper.APIresponse("Account registered", 201, "success", user.FormatUser(row, token)))
}
func (h *userHandler) Login(c *gin.Context) {
	var input user.LoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		userError(c, 422, "Invalid login", helper.FormatValidationError(err))
		return
	}
	row, err := h.userService.Login(input)
	if err != nil {
		userError(c, 401, "Invalid email or password", nil)
		return
	}
	token, err := h.authService.GenerateToken(row.ID)
	if err != nil {
		userError(c, 500, "Login token unavailable", nil)
		return
	}
	c.JSON(200, helper.APIresponse("Logged in", 200, "success", user.FormatUser(row, token)))
}
func (h *userHandler) CheckEmailAvaialability(c *gin.Context) {
	var input user.CheckEmailInput
	if err := c.ShouldBindJSON(&input); err != nil {
		userError(c, 422, "Invalid email", helper.FormatValidationError(err))
		return
	}
	ok, err := h.userService.IsEmailAvailable(input)
	if err != nil {
		userError(c, 500, "Check failed", nil)
		return
	}
	c.JSON(200, helper.APIresponse("Email checked", 200, "success", gin.H{"is_available": ok}))
}
func (h *userHandler) FetchUser(c *gin.Context) {
	current := c.MustGet("currentUser").(user.User)
	c.JSON(200, helper.APIresponse("User profile", 200, "success", user.FormatUser(current, "")))
}
