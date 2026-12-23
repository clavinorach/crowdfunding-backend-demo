package campaign

import (
	"errors"
	"fmt"
	"github.com/gosimple/slug"
)

var ErrForbidden = errors.New("not an owner of the campaign")

type Service interface {
	GetCampaigns(int) ([]Campaign, error)
	GetCampaignById(GetCampaignDetailInput) (Campaign, error)
	CreateCampaign(CreateCampaignInput) (Campaign, error)
	UpdateCampaign(GetCampaignDetailInput, CreateCampaignInput) (Campaign, error)
}
type service struct{ repository Repository }

func NewService(r Repository) *service { return &service{r} }
func (s *service) GetCampaigns(id int) ([]Campaign, error) {
	if id > 0 {
		return s.repository.FindByUserID(id)
	}
	return s.repository.FindAll()
}
func (s *service) GetCampaignById(input GetCampaignDetailInput) (Campaign, error) {
	return s.repository.FindByID(input.ID)
}
func (s *service) CreateCampaign(input CreateCampaignInput) (Campaign, error) {
	if input.GoalAmount <= 0 || input.GoalAmount > 1000000000 || input.User.ID <= 0 {
		return Campaign{}, errors.New("invalid campaign")
	}
	row := Campaign{Name: input.Name, ShortDescription: input.ShortDescription, Description: input.Description, Perks: input.Perks, GoalAmount: input.GoalAmount, UserID: input.User.ID, Slug: slug.Make(fmt.Sprintf("%s %d", input.Name, input.User.ID))}
	return s.repository.Save(row)
}
func (s *service) UpdateCampaign(id GetCampaignDetailInput, input CreateCampaignInput) (Campaign, error) {
	row, err := s.repository.FindByID(id.ID)
	if err != nil {
		return row, err
	}
	if row.UserID != input.User.ID {
		return row, ErrForbidden
	}
	if input.GoalAmount <= 0 || input.GoalAmount > 1000000000 {
		return row, errors.New("invalid goal")
	}
	row.Name = input.Name
	row.ShortDescription = input.ShortDescription
	row.Description = input.Description
	row.Perks = input.Perks
	row.GoalAmount = input.GoalAmount
	return s.repository.Update(row)
}
