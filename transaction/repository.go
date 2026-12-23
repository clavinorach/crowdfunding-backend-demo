package transaction

import (
	"fundraising-web/campaign"
	"gorm.io/gorm"
)

type repository struct{ db *gorm.DB }
type Repository interface {
	GetByCampaignID(int) ([]Transaction, error)
	GetByUserID(int) ([]Transaction, error)
	Save(Transaction) (Transaction, error)
	ConfirmDemoPayment(int, int) (Transaction, error)
}

func NewRepository(db *gorm.DB) *repository { return &repository{db} }
func (r *repository) GetByCampaignID(id int) ([]Transaction, error) {
	var rows []Transaction
	err := r.db.Preload("User").Where("campaign_id = ?", id).Order("id desc").Find(&rows).Error
	return rows, err
}
func (r *repository) GetByUserID(id int) ([]Transaction, error) {
	var rows []Transaction
	err := r.db.Preload("Campaign.CampaignImages", "campaign_images.is_primary = 1").Where("user_id = ?", id).Order("id desc").Find(&rows).Error
	return rows, err
}
func (r *repository) Save(row Transaction) (Transaction, error) {
	err := r.db.Create(&row).Error
	return row, err
}
func (r *repository) ConfirmDemoPayment(id, userID int) (Transaction, error) {
	var row Transaction
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ? AND user_id = ?", id, userID).First(&row).Error; err != nil {
			return err
		}
		if row.Status == "paid" {
			return nil
		}
		if row.Status != "pending" {
			return ErrConflict
		}
		result := tx.Model(&Transaction{}).Where("id = ? AND user_id = ? AND status = ?", id, userID, "pending").Update("status", "paid")
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrConflict
		}
		result = tx.Model(&campaign.Campaign{}).Where("id = ?", row.CampaignID).Updates(map[string]interface{}{"current_amount": gorm.Expr("current_amount + ?", row.Amount), "backer_count": gorm.Expr("backer_count + 1")})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return gorm.ErrRecordNotFound
		}
		row.Status = "paid"
		return nil
	})
	return row, err
}
