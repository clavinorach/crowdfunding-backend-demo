package transaction

import "fundraising-web/user"

type GetCampaignTransactionsInput struct {
	ID   int       `uri:"id" binding:"required,min=1"`
	User user.User `json:"-"`
}
type CreateTransactionInput struct {
	Amount     int       `json:"amount" binding:"required,min=1,max=1000000000"`
	CampaignID int       `json:"campaign_id" binding:"required,min=1"`
	User       user.User `json:"-"`
}
