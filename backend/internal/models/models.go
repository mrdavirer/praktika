package models

import (
    "time"

    "gorm.io/gorm"
)

type User struct {
    ID        uint           `gorm:"primaryKey" json:"id"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

    Email    string `gorm:"uniqueIndex;size:255" json:"email"`
    Password string `json:"-"`
    Name     string `json:"name"`
    Role     string `json:"role"` // admin, manager, warehouse
}

type Category struct {
    ID   uint   `gorm:"primaryKey" json:"id"`
    Name string `json:"name"`
}

type Supplier struct {
    ID   uint   `gorm:"primaryKey" json:"id"`
    Name string `json:"name"`
}

type Product struct {
    ID          uint    `gorm:"primaryKey" json:"id"`
    SKU         string  `gorm:"uniqueIndex;size:100" json:"sku"`
    Name        string  `json:"name"`
    Description string  `json:"description"`
    CategoryID  *uint   `json:"category_id"`
    Category    *Category
    Unit        string  `json:"unit"` // e.g. pcs, kg
}

type StockItem struct {
    ID         uint       `gorm:"primaryKey" json:"id"`
    ProductID  uint       `json:"product_id"`
    Product    Product
    SupplierID *uint      `json:"supplier_id"`
    Supplier   *Supplier
    Quantity   int        `json:"quantity"`
    Price      float64    `json:"price"`
    ExpiryDate *time.Time `json:"expiry_date"`
    CreatedAt  time.Time  `json:"created_at"`
}

type Order struct {
    ID         uint        `gorm:"primaryKey" json:"id"`
    CreatedAt  time.Time   `json:"created_at"`
    UpdatedAt  time.Time   `json:"updated_at"`
    Status     string      `json:"status"` // new, reserved, shipped, cancelled
    Items      []OrderItem `json:"items"`
}

type OrderItem struct {
    ID        uint    `gorm:"primaryKey" json:"id"`
    OrderID   uint    `json:"order_id"`
    ProductID uint    `json:"product_id"`
    Product   Product `json:"product"`
    Quantity  int     `json:"quantity"`
}
