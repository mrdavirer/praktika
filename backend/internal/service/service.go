package service

import (
    "errors"
    "time"

    "golang.org/x/crypto/bcrypt"
    "github.com/golang-jwt/jwt/v4"

    "warehouse/internal/config"
    "warehouse/internal/dto"
    "warehouse/internal/models"
    "warehouse/internal/repository"
)

type Service struct{
    repo *repository.Repository
    cfg  *config.Config
}

func NewService(r *repository.Repository, cfg *config.Config) *Service {
    return &Service{repo: r, cfg: cfg}
}

// Auth
func (s *Service) Register(req *dto.RegisterRequest) error {
    _, err := s.repo.GetUserByEmail(req.Email)
    if err == nil {
        return errors.New("user exists")
    }
    pw, _ := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    u := &models.User{Email: req.Email, Password: string(pw), Name: req.Name, Role: req.Role}
    return s.repo.CreateUser(u)
}

func (s *Service) Login(req *dto.LoginRequest) (string, error) {
    u, err := s.repo.GetUserByEmail(req.Email)
    if err != nil {
        return "", errors.New("invalid credentials")
    }
    if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
        return "", errors.New("invalid credentials")
    }
    // generate jwt
    claims := jwt.MapClaims{
        "sub": u.ID,
        "email": u.Email,
        "role": u.Role,
        "exp": time.Now().Add(time.Minute * time.Duration(s.cfg.TokenExpiry)).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signed, err := token.SignedString([]byte(s.cfg.JwtSecret))
    if err != nil {
        return "", err
    }
    return signed, nil
}

// Products
func (s *Service) CreateProduct(p *models.Product) error {
    return s.repo.CreateProduct(p)
}
func (s *Service) UpdateProduct(p *models.Product) error {
    return s.repo.UpdateProduct(p)
}
func (s *Service) GetProduct(id uint) (*models.Product, error) { return s.repo.GetProductByID(id) }
func (s *Service) DeleteProduct(id uint) error { return s.repo.DeleteProduct(id) }
func (s *Service) ListProducts(page, limit int) ([]models.Product, int64, error) {
    offset := (page - 1) * limit
    return s.repo.ListProducts(offset, limit)
}

// Warehouse
func (s *Service) ReceiveStock(si *models.StockItem) error {
    si.CreatedAt = time.Now()
    return s.repo.AddStock(si)
}

// Orders
func (s *Service) CreateOrder(o *models.Order) error {
    o.Status = "new"
    return s.repo.CreateOrder(o)
}
func (s *Service) GetOrder(id uint) (*models.Order, error) { return s.repo.GetOrderByID(id) }
func (s *Service) ListOrders(page, limit int) ([]models.Order, int64, error) {
    offset := (page - 1) * limit
    return s.repo.ListOrders(offset, limit)
}
