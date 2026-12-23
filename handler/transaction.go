package handler

import (
	"errors"
	"fundraising-web/helper"
	"fundraising-web/transaction"
	"fundraising-web/user"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strconv"
)

type transactionHandler struct{ service transaction.Service }

func NewTransactionHandler(s transaction.Service) *transactionHandler { return &transactionHandler{s} }
func txError(c *gin.Context, err error) {
	code := 400
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		code = 404
	case errors.Is(err, transaction.ErrForbidden):
		code = 403
	case errors.Is(err, transaction.ErrConflict):
		code = 409
	}
	c.JSON(code, helper.APIresponse(http.StatusText(code), code, "error", nil))
}
func (h *transactionHandler) GetCampaignTransactions(c *gin.Context) {
	var input transaction.GetCampaignTransactionsInput
	if err := c.ShouldBindUri(&input); err != nil {
		txError(c, err)
		return
	}
	input.User = c.MustGet("currentUser").(user.User)
	rows, err := h.service.GetTransactionsByCampaignID(input)
	if err != nil {
		txError(c, err)
		return
	}
	c.JSON(200, helper.APIresponse("Campaign transactions", 200, "success", transaction.FormatCampaignTransactions(rows)))
}
func (h *transactionHandler) GetUserTransactions(c *gin.Context) {
	current := c.MustGet("currentUser").(user.User)
	rows, err := h.service.GetTransactionsByUserID(current.ID)
	if err != nil {
		txError(c, err)
		return
	}
	c.JSON(200, helper.APIresponse("User transactions", 200, "success", transaction.FormatUserTransactions(rows)))
}
func (h *transactionHandler) CreateTransaction(c *gin.Context) {
	var input transaction.CreateTransactionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(422, helper.APIresponse("Invalid transaction", 422, "error", helper.FormatValidationError(err)))
		return
	}
	input.User = c.MustGet("currentUser").(user.User)
	row, err := h.service.CreateTransaction(input)
	if err != nil {
		txError(c, err)
		return
	}
	c.JSON(201, helper.APIresponse("Demo pledge created", 201, "success", transaction.FormatTransaction(row)))
}
func (h *transactionHandler) ConfirmDemoPayment(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(400, helper.APIresponse("Invalid transaction ID", 400, "error", nil))
		return
	}
	current := c.MustGet("currentUser").(user.User)
	row, err := h.service.ConfirmDemoPayment(id, current.ID)
	if err != nil {
		txError(c, err)
		return
	}
	c.JSON(200, helper.APIresponse("Demo pledge confirmed (no money moved)", 200, "success", transaction.FormatTransaction(row)))
}
