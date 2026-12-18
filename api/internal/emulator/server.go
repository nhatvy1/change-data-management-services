package emulator

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"CDMS/internal/change"
	"CDMS/internal/ingestion/excel"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type Server struct {
	store *Store
}

func NewServer(store *Store) *Server {
	if store == nil {
		panic("emulator: Store is nil")
	}
	return &Server{store: store}
}

type productResponse struct {
	ProductID     string  `json:"product_id"`
	SKU           string  `json:"sku"`
	Name          string  `json:"name"`
	Description   string  `json:"description"`
	Price         float64 `json:"price"`
	StockQuantity int     `json:"stock_quantity"`
	Status        string  `json:"status"`
	Version       int     `json:"version"`
	UpdatedAt     string  `json:"updated_at"`
}

func toProductResponse(product change.Product) productResponse {
	return productResponse{
		ProductID:     product.ProductID,
		SKU:           product.SKU,
		Name:          product.Name,
		Description:   product.Description,
		Price:         product.Price,
		StockQuantity: product.StockQuantity,
		Status:        product.Status,
		Version:       product.Version,
		UpdatedAt:     product.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (s *Server) Router() *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowMethods:    []string{"GET", "POST", "PATCH", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:    []string{"Origin", "Content-Type", "Accept", "Authorization"},
		MaxAge:          12 * time.Hour,
	}))

	r.GET("/health", s.health)

	api := r.Group("/api/v1")
	api.GET("/admin/fault", s.getFault)
	api.POST("/admin/fault", s.setFault)

	products := api.Group("/products")
	products.Use(s.faultMiddleware())
	products.GET("", s.listProducts)
	products.POST("", s.createProduct)
	products.GET("/export.xlsx", s.exportExcel)
	products.GET("/:id", s.getProduct)
	products.PATCH("/:id", s.updateProduct)
	products.POST("/:id/random-update", s.randomUpdate)

	return r
}

func (s *Server) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":     "ok",
		"service":    "inventory-emulator",
		"fault_mode": s.store.FaultMode(),
	})
}

func (s *Server) faultMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch s.store.FaultMode() {
		case FaultError:
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"error": "injected inventory outage",
			})
			return
		case FaultSlow:
			timer := time.NewTimer(4 * time.Second)
			defer timer.Stop()
			select {
			case <-timer.C:
			case <-c.Request.Context().Done():
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

func (s *Server) listProducts(c *gin.Context) {
	page, err := parseIntQuery(c, "page", 1)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	pageSize, err := parseIntQuery(c, "page_size", 50)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var since *time.Time
	if raw := strings.TrimSpace(c.Query("updated_since")); raw != "" {
		parsed, parseErr := change.ParseTime(raw)
		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "updated_since: " + parseErr.Error()})
			return
		}
		since = &parsed
	}

	items, total, totalPages := s.store.List(since, page, pageSize)
	responseItems := make([]productResponse, 0, len(items))
	for _, product := range items {
		responseItems = append(responseItems, toProductResponse(product))
	}
	c.JSON(http.StatusOK, gin.H{
		"items": responseItems,
		"pagination": gin.H{
			"page":        max(page, 1),
			"page_size":   clampPageSize(pageSize),
			"total":       total,
			"total_pages": totalPages,
		},
	})
}

func (s *Server) getProduct(c *gin.Context) {
	product, ok := s.store.Get(c.Param("id"))
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": ErrNotFound.Error()})
		return
	}
	c.JSON(http.StatusOK, toProductResponse(product))
}

func (s *Server) createProduct(c *gin.Context) {
	var req CreateRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil && err.Error() != "EOF" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body: " + err.Error()})
			return
		}
	}

	product, err := s.store.Create(req)
	if err != nil {
		writeStoreError(c, err)
		return
	}
	c.JSON(http.StatusCreated, toProductResponse(product))
}

func (s *Server) updateProduct(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body: " + err.Error()})
		return
	}
	product, err := s.store.Update(c.Param("id"), req)
	if err != nil {
		writeStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, toProductResponse(product))
}

func (s *Server) randomUpdate(c *gin.Context) {
	product, err := s.store.RandomUpdate(c.Param("id"))
	if err != nil {
		writeStoreError(c, err)
		return
	}
	c.JSON(http.StatusOK, toProductResponse(product))
}

func (s *Server) exportExcel(c *gin.Context) {
	products := s.store.All()
	data, err := excel.BuildWorkbook(products)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not build workbook"})
		return
	}
	c.Header("Content-Disposition", `attachment; filename="inventory-products.xlsx"`)
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

func (s *Server) getFault(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"mode": s.store.FaultMode()})
}

func (s *Server) setFault(c *gin.Context) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON body"})
		return
	}
	if err := s.store.SetFaultMode(req.Mode); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"mode": s.store.FaultMode()})
}

func writeStoreError(c *gin.Context, err error) {
	var vErr *change.ValidationError
	switch {
	case errors.As(err, &vErr):
		c.JSON(http.StatusBadRequest, gin.H{"error": vErr.Error(), "detail": vErr.Fields})
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrProductIDInUse):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal emulator error"})
	}
}

func parseIntQuery(c *gin.Context, key string, fallback int) (int, error) {
	raw := strings.TrimSpace(c.Query(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, errors.New(key + " must be an integer")
	}
	return value, nil
}

func clampPageSize(size int) int {
	if size < 1 {
		return 50
	}
	if size > 200 {
		return 200
	}
	return size
}
