package handler

import (
	"errors"
	"fundraising-web/campaign"
	"fundraising-web/helper"
	"fundraising-web/user"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"net/http"
	"strconv"
)

type campaignHandler struct{ service campaign.Service }

func NewCampaignHandler(s campaign.Service) *campaignHandler { return &campaignHandler{s} }
func campaignError(c *gin.Context, err error) {
	code := 400
	if errors.Is(err, gorm.ErrRecordNotFound) {
		code = 404
	}
	if errors.Is(err, campaign.ErrForbidden) {
		code = 403
	}
	c.JSON(code, helper.APIresponse(http.StatusText(code), code, "error", nil))
}
func (h *campaignHandler) GetCampaigns(c *gin.Context) {
	id := 0
	if q := c.Query("user_id"); q != "" {
		var err error
		id, err = strconv.Atoi(q)
		if err != nil || id <= 0 {
			c.JSON(400, helper.APIresponse("Invalid user_id", 400, "error", nil))
			return
		}
	}
	rows, err := h.service.GetCampaigns(id)
	if err != nil {
		campaignError(c, err)
		return
	}
	c.JSON(200, helper.APIresponse("Campaigns", 200, "success", campaign.FormatCampaigns(rows)))
}
func (h *campaignHandler) GetCampaign(c *gin.Context) {
	var input campaign.GetCampaignDetailInput
	if err := c.ShouldBindUri(&input); err != nil {
		campaignError(c, err)
		return
	}
	row, err := h.service.GetCampaignById(input)
	if err != nil {
		campaignError(c, err)
		return
	}
	c.JSON(200, helper.APIresponse("Campaign detail", 200, "success", campaign.FormatCampaignDetail(row)))
}
func (h *campaignHandler) CreateCampaign(c *gin.Context) {
	var input campaign.CreateCampaignInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(422, helper.APIresponse("Invalid campaign", 422, "error", helper.FormatValidationError(err)))
		return
	}
	input.User = c.MustGet("currentUser").(user.User)
	row, err := h.service.CreateCampaign(input)
	if err != nil {
		campaignError(c, err)
		return
	}
	c.JSON(201, helper.APIresponse("Campaign created", 201, "success", campaign.FormatCampaign(row)))
}
func (h *campaignHandler) UpdateCampaign(c *gin.Context) {
	var id campaign.GetCampaignDetailInput
	if err := c.ShouldBindUri(&id); err != nil {
		campaignError(c, err)
		return
	}
	var input campaign.CreateCampaignInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(422, helper.APIresponse("Invalid campaign", 422, "error", helper.FormatValidationError(err)))
		return
	}
	input.User = c.MustGet("currentUser").(user.User)
	row, err := h.service.UpdateCampaign(id, input)
	if err != nil {
		campaignError(c, err)
		return
	}
	c.JSON(200, helper.APIresponse("Campaign updated", 200, "success", campaign.FormatCampaign(row)))
}
