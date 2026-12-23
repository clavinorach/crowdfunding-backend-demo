package transaction

import (
	"errors"
	"fundraising-web/campaign"
)

var ErrForbidden = errors.New("not owner of campaign")
var ErrConflict = errors.New("transaction cannot be confirmed")

type service struct {
	repository         Repository
	campaignRepository campaign.Repository
}
type Service interface {
	GetTransactionsByCampaignID(GetCampaignTransactionsInput) ([]Transaction, error)
	GetTransactionsByUserID(int) ([]Transaction, error)
	CreateTransaction(CreateTransactionInput) (Transaction, error)
	ConfirmDemoPayment(int, int) (Transaction, error)
}

func NewService(r Repository, c campaign.Repository) *service { return &service{r, c} }
func (s *service) GetTransactionsByCampaignID(input GetCampaignTransactionsInput) ([]Transaction, error) {
	c, err := s.campaignRepository.FindByID(input.ID)
	if err != nil {
		return nil, err
	}
	if c.UserID != input.User.ID {
		return nil, ErrForbidden
	}
	return s.repository.GetByCampaignID(input.ID)
}
func (s *service) GetTransactionsByUserID(id int) ([]Transaction, error) {
	return s.repository.GetByUserID(id)
}
func (s *service) CreateTransaction(input CreateTransactionInput) (Transaction, error) {
	if input.User.ID <= 0 || input.Amount <= 0 || input.Amount > 1000000000 || input.CampaignID <= 0 {
		return Transaction{}, errors.New("invalid transaction")
	}
	if _, err := s.campaignRepository.FindByID(input.CampaignID); err != nil {
		return Transaction{}, err
	}
	return s.repository.Save(Transaction{CampaignID: input.CampaignID, UserID: input.User.ID, Amount: input.Amount, Status: "pending"})
}
func (s *service) ConfirmDemoPayment(id, userID int) (Transaction, error) {
	if id <= 0 || userID <= 0 {
		return Transaction{}, ErrConflict
	}
	return s.repository.ConfirmDemoPayment(id, userID)
}
