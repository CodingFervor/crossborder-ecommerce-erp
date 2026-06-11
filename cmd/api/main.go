package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/CodingFervor/crossborder-ecommerce-erp/internal/database"
)

func main() {
	r := gin.Default()

	r.POST("/api/v1/auth/register", func(c *gin.Context) { c.JSON(201, gin.H{"code": 201, "message": "registered"}) })
	r.POST("/api/v1/auth/login", func(c *gin.Context) { c.JSON(200, gin.H{"code": 200, "data": gin.H{"token": "mock"}}) })

	api := r.Group("/api/v1")
	// TODO: add auth middleware
	{
		// Platforms
		api.POST("/platforms", func(c *gin.Context) { c.JSON(201, gin.H{"message": "platform connected"}) })
		api.GET("/platforms", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.POST("/platforms/:id/sync", func(c *gin.Context) { c.JSON(200, gin.H{"message": "sync started"}) })

		// Products
		api.POST("/products", func(c *gin.Context) { c.JSON(201, gin.H{"message": "product created"}) })
		api.GET("/products", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.PUT("/products/:id", func(c *gin.Context) { c.JSON(200, gin.H{"message": "updated"}) })
		api.DELETE("/products/:id", func(c *gin.Context) { c.JSON(200, gin.H{"message": "deleted"}) })

		// Inventory
		api.GET("/inventory", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.POST("/inventory/adjust", func(c *gin.Context) { c.JSON(200, gin.H{"message": "adjusted"}) })
		api.GET("/inventory/alerts", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })

		// Orders
		api.GET("/orders", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.GET("/orders/:id", func(c *gin.Context) { c.JSON(200, gin.H{"data": gin.H{}}) })
		api.PUT("/orders/:id/ship", func(c *gin.Context) { c.JSON(200, gin.H{"message": "shipped"}) })
		api.PUT("/orders/:id/cancel", func(c *gin.Context) { c.JSON(200, gin.H{"message": "cancelled"}) })

		// Warehouses
		api.POST("/warehouses", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.GET("/warehouses", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })

		// Suppliers & Procurement
		api.POST("/suppliers", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.GET("/suppliers", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.POST("/purchase-orders", func(c *gin.Context) { c.JSON(201, gin.H{"message": "created"}) })
		api.GET("/purchase-orders", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })

		// Profit & Reports
		api.GET("/profit/orders", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.GET("/profit/summary", func(c *gin.Context) { c.JSON(200, gin.H{"data": gin.H{"total_revenue": 0, "total_cost": 0, "total_profit": 0}}) })
		api.GET("/reports/sales", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.GET("/reports/inventory-turnover", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.GET("/reports/export", func(c *gin.Context) { c.JSON(200, gin.H{"message": "export started"}) })

		// Exchange rates
		api.GET("/exchange-rates", func(c *gin.Context) { c.JSON(200, gin.H{"data": []interface{}{}}) })
		api.POST("/exchange-rates/refresh", func(c *gin.Context) { c.JSON(200, gin.H{"message": "rates refreshed"}) })

		// Logistics tracking
		api.GET("/logistics/:tracking_no", func(c *gin.Context) { c.JSON(200, gin.H{"data": gin.H{"status": "in_transit"}}) })
	}

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	log.Println("Cross-border ERP starting on :8080")
	addr := ":" + strconv.Itoa(8080)
	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		logger.Info("server listening", "port", 8080)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("forced shutdown", "error", err)
	}
	logger.Info("server exited")
}
