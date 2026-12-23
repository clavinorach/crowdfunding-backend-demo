package campaign

import "gorm.io/gorm"

type Repository interface {
	FindAll() ([]Campaign, error)
	FindByUserID(int) ([]Campaign, error)
	FindByID(int) (Campaign, error)
	Save(Campaign) (Campaign, error)
	Update(Campaign) (Campaign, error)
}
type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) *repository { return &repository{db} }
func (r *repository) FindAll() ([]Campaign, error) {
	var rows []Campaign
	err := r.db.Preload("CampaignImages", "campaign_images.is_primary = 1").Order("id desc").Find(&rows).Error
	return rows, err
}
func (r *repository) FindByUserID(id int) ([]Campaign, error) {
	var rows []Campaign
	err := r.db.Where("user_id = ?", id).Preload("CampaignImages", "campaign_images.is_primary = 1").Order("id desc").Find(&rows).Error
	return rows, err
}
func (r *repository) FindByID(id int) (Campaign, error) {
	var row Campaign
	err := r.db.Preload("User").Preload("CampaignImages", func(db *gorm.DB) *gorm.DB { return db.Order("is_primary desc, id asc") }).First(&row, id).Error
	return row, err
}
func (r *repository) Save(row Campaign) (Campaign, error) {
	err := r.db.Create(&row).Error
	return row, err
}
func (r *repository) Update(row Campaign) (Campaign, error) {
	result := r.db.Model(&Campaign{}).Where("id = ? AND user_id = ?", row.ID, row.UserID).Updates(map[string]interface{}{"name": row.Name, "short_description": row.ShortDescription, "description": row.Description, "perks": row.Perks, "goal_amount": row.GoalAmount})
	if result.Error != nil {
		return Campaign{}, result.Error
	}
	if result.RowsAffected != 1 {
		return Campaign{}, gorm.ErrRecordNotFound
	}
	return r.FindByID(row.ID)
}
