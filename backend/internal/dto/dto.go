package dto

type RegisterRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required,min=6"`
    Name     string `json:"name" binding:"required"`
    Role     string `json:"role" binding:"required,oneof=admin manager warehouse"`
}

type LoginRequest struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

type ProductCreate struct {
    SKU         string `json:"sku" binding:"required"`
    Name        string `json:"name" binding:"required"`
    Description string `json:"description"`
    CategoryID  *uint  `json:"category_id"`
    Unit        string `json:"unit" binding:"required"`
}

type PaginationQuery struct {
    Page  int `form:"page,default=1"`
    Limit int `form:"limit,default=20"`
}
