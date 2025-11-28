package server

import (
    "github.com/gin-gonic/gin"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"

    "warehouse/internal/config"
    "warehouse/internal/controller"
    "warehouse/internal/middleware"
    "warehouse/internal/repository"
    "warehouse/internal/service"
)

type Server struct {
    cfg *config.Config
    r   *gin.Engine
}

func NewServer(cfg *config.Config) *Server {
    r := gin.Default()

    // DB
    db, err := gorm.Open(postgres.Open(cfg.DBUrl), &gorm.Config{})
    if err != nil {
        panic(err)
    }

    // create layers
    repo := repository.NewRepository(db)
    svc := service.NewService(repo, cfg)
    ctrl := controller.NewController(svc)

    // middleware
    r.Use(gin.Logger())
    r.Use(gin.Recovery())

    api := r.Group("/api")

    // auth
    api.POST("/auth/register", ctrl.Auth.Register)
    api.POST("/auth/login", ctrl.Auth.Login)

    // protected
    protected := api.Group("")
    protected.Use(middleware.JwtAuthMiddleware(cfg.JwtSecret))

    protected.GET("/products", ctrl.Products.List)
    protected.POST("/products", ctrl.Products.Create)
    protected.GET("/products/:id", ctrl.Products.Get)
    protected.PUT("/products/:id", ctrl.Products.Update)
    protected.DELETE("/products/:id", ctrl.Products.Delete)

    protected.GET("/orders", ctrl.Orders.List)
    protected.POST("/orders", ctrl.Orders.Create)
    protected.GET("/orders/:id", ctrl.Orders.Get)

    protected.POST("/warehouse/receive", ctrl.Warehouse.Receive)
    protected.POST("/warehouse/writeoff", ctrl.Warehouse.WriteOff)
    protected.POST("/warehouse/inventory", ctrl.Warehouse.Inventory)

    return &Server{cfg: cfg, r: r}
}

func (s *Server) Run() error {
    addr := ":" + s.cfg.Port
    return s.r.Run(addr)
}
