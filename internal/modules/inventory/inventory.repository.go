package inventory

import "gorm.io/gorm"

type Repository struct {
	DB *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{DB: db}
}

func (r *Repository) Create(item *InventoryItem) error {
	return r.DB.Create(item).Error
}

func (r *Repository) FindAll(items *[]InventoryItem) error {
	return r.DB.Find(items).Error
}

func (r *Repository) FindByID(id uint, item *InventoryItem) error {
	return r.DB.First(item, id).Error
}

func (r *Repository) Update(item *InventoryItem) error {
	return r.DB.Save(item).Error
}

func (r *Repository) Delete(id uint) error {
	return r.DB.Delete(&InventoryItem{}, id).Error
}
