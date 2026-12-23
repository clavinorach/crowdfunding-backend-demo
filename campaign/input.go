package campaign

import "fundraising-web/user"

type GetCampaignDetailInput struct {
	ID int `uri:"id" binding:"required,min=1"`
}
type CreateCampaignInput struct {
	Name             string    `json:"name" binding:"required,max=150"`
	ShortDescription string    `json:"short_description" binding:"required,max=500"`
	Description      string    `json:"description" binding:"required,max=10000"`
	GoalAmount       int       `json:"goal_amount" binding:"required,min=1,max=1000000000"`
	Perks            string    `json:"perks" binding:"required,max=2000"`
	User             user.User `json:"-"`
}
