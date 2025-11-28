package controller

import (
    "net/http"
    "strconv"

    "github.com/gin-gonic/gin"

    "warehouse/internal/dto"
    "warehouse/internal/models"
    "warehouse/internal/service"
)

type Controller struct{
    Auth *AuthController
    Products *ProductController
    Orders *OrderController
    Warehouse *WarehouseController
}

func NewController(s *service.Service) *Controller {
    return &Controller{
        Auth: &AuthController{svc: s},
        Products: &ProductController{svc: s},
        Orders: &OrderController{svc: s},
        Warehouse: &WarehouseController{svc: s},
    }
}

// --- Auth
type AuthController struct{ svc *service.Service }

func (a *AuthController) Register(c *gin.Context) {
    var req dto.RegisterRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := a.svc.Register(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"status": "ok"})
}
func (a *AuthController) Login(c *gin.Context) {
    var req dto.LoginRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    token, err := a.svc.Login(&req)
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"token": token})
}

// --- Products
type ProductController struct{ svc *service.Service }

func (p *ProductController) Create(c *gin.Context) {
    role := c.GetString("role")
    if role != "admin" && role != "manager" {
        c.JSON(http.StatusForbidden, gin.H{"error":"forbidden"})
        return
    }
    var req dto.ProductCreate
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    prod := &models.Product{SKU: req.SKU, Name: req.Name, Description: req.Description, CategoryID: req.CategoryID, Unit: req.Unit}
    if err := p.svc.CreateProduct(prod); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"product": prod})
}

func (p *ProductController) List(c *gin.Context) {
    pageStr := c.DefaultQuery("page", "1")
    limitStr := c.DefaultQuery("limit", "20")
    page, _ := strconv.Atoi(pageStr)
    limit, _ := strconv.Atoi(limitStr)
    list, total, err := p.svc.ListProducts(page, limit)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"items": list, "total": total})
}

func (p *ProductController) Get(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    prod, err := p.svc.GetProduct(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"product": prod})
}

func (p *ProductController) Update(c *gin.Context) {
    role := c.GetString("role")
    if role != "admin" && role != "manager" {
        c.JSON(http.StatusForbidden, gin.H{"error":"forbidden"})
        return
    }
    id, _ := strconv.Atoi(c.Param("id"))
    var req dto.ProductCreate
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    prod, err := p.svc.GetProduct(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
        return
    }
    prod.SKU = req.SKU
    prod.Name = req.Name
    prod.Description = req.Description
    prod.CategoryID = req.CategoryID
    prod.Unit = req.Unit
    if err := p.svc.UpdateProduct(prod); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"product": prod})
}

func (p *ProductController) Delete(c *gin.Context) {
    role := c.GetString("role")
    if role != "admin" {
        c.JSON(http.StatusForbidden, gin.H{"error":"forbidden"})
        return
    }
    id, _ := strconv.Atoi(c.Param("id"))
    if err := p.svc.DeleteProduct(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// --- Orders
type OrderController struct{ svc *service.Service }

func (o *OrderController) Create(c *gin.Context) {
    role := c.GetString("role")
    if role != "admin" && role != "manager" {
        c.JSON(http.StatusForbidden, gin.H{"error":"forbidden"})
        return
    }
    var ord models.Order
    if err := c.ShouldBindJSON(&ord); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := o.svc.CreateOrder(&ord); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusCreated, gin.H{"order": ord})
}

func (o *OrderController) List(c *gin.Context) {
    pageStr := c.DefaultQuery("page", "1")
    limitStr := c.DefaultQuery("limit", "20")
    page, _ := strconv.Atoi(pageStr)
    limit, _ := strconv.Atoi(limitStr)
    list, total, err := o.svc.ListOrders(page, limit)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"items": list, "total": total})
}

func (o *OrderController) Get(c *gin.Context) {
    id, _ := strconv.Atoi(c.Param("id"))
    ord, err := o.svc.GetOrder(uint(id))
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
        return
    }
    c.JSON(http.StatusOK, gin.H{"order": ord})
}

// --- Warehouse
type WarehouseController struct{ svc *service.Service }

func (w *WarehouseController) Receive(c *gin.Context) {
    role := c.GetString("role")
    if role != "admin" && role != "warehouse" {
        c.JSON(http.StatusForbidden, gin.H{"error":"forbidden"})
        return
    }
    var si models.StockItem
    if err := c.ShouldBindJSON(&si); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    if err := w.svc.ReceiveStock(&si); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"status": "received"})
}

func (w *WarehouseController) WriteOff(c *gin.Context) {
    role := c.GetString("role")
    if role != "admin" && role != "warehouse" {
        c.JSON(http.StatusForbidden, gin.H{"error":"forbidden"})
        return
    }
    var body struct{ ProductID uint `json:"product_id"`; Quantity int `json:"quantity"` }
    if err := c.ShouldBindJSON(&body); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()}); return
    }
    c.JSON(http.StatusOK, gin.H{"status": "writeoff OK (demo)"})
}

func (w *WarehouseController) Inventory(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"status": "inventory done (demo)"})
}
