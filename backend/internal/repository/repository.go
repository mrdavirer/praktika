package repository

import (
    "gorm.io/gorm"
    "warehouse/internal/models"
)

type Repository struct{
    db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
    db.AutoMigrate(&models.User{}, &models.Category{}, &models.Supplier{}, &models.Product{}, &models.StockItem{}, &models.Order{}, &models.OrderItem{})
    return &Repository{db: db}
}

// Users
func (r *Repository) CreateUser(u *models.User) error {
    return r.db.Create(u).Error
}
func (r *Repository) GetUserByEmail(email string) (*models.User, error) {
    var u models.User
    if err := r.db.Where("email = ?", email).First(&u).Error; err != nil {
        return nil, err
    }
    return &u, nil
}

// Products
func (r *Repository) CreateProduct(p *models.Product) error {
    return r.db.Create(p).Error
}
func (r *Repository) UpdateProduct(p *models.Product) error {
    return r.db.Save(p).Error
}
func (r *Repository) GetProductByID(id uint) (*models.Product, error) {
    var p models.Product
    if err := r.db.Preload("Category").First(&p, id).Error; err != nil {
        return nil, err
    }
    return &p, nil
}
func (r *Repository) DeleteProduct(id uint) error {
    return r.db.Delete(&models.Product{}, id).Error
}
func (r *Repository) ListProducts(offset, limit int) ([]models.Product, int64, error) {
    var list []models.Product
    var total int64
    q := r.db.Model(&models.Product{}).Preload("Category")
    q.Count(&total)
    if err := q.Offset(offset).Limit(limit).Find(&list).Error; err != nil {
        return nil, 0, err
    }
    return list, total, nil
}

// Warehouse operations
func (r *Repository) AddStock(si *models.StockItem) error {
    return r.db.Create(si).Error
}

func (r *Repository) GetStockByProduct(productID uint) ([]models.StockItem, error) {
    var items []models.StockItem
    if err := r.db.Where("product_id = ?", productID).Preload("Supplier").Find(&items).Error; err != nil {
        return nil, err
    }
    return items, nil
}

// Orders
func (r *Repository) CreateOrder(o *models.Order) error {
    return r.db.Create(o).Error
}
func (r *Repository) GetOrderByID(id uint) (*models.Order, error) {
    var o models.Order
    if err := r.db.Preload("Items.Product").First(&o, id).Error; err != nil {
        return nil, err
    }
    return &o, nil
}
func (r *Repository) ListOrders(offset, limit int) ([]models.Order, int64, error) {
    var list []models.Order
    var total int64
    q := r.db.Model(&models.Order{}).Preload("Items.Product")
    q.Count(&total)
    if err := q.Offset(offset).Limit(limit).Find(&list).Error; err != nil {
        return nil, 0, err
    }
    return list, total, nil
}
