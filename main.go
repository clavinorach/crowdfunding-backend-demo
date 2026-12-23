package main

import (
	"errors"
	"fundraising-web/auth"
	"fundraising-web/campaign"
	"fundraising-web/handler"
	"fundraising-web/helper"
	"fundraising-web/transaction"
	"fundraising-web/user"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"log"
	_ "modernc.org/sqlite"
	"net/http"
	"os"
	"strings"
	"time"
)

func openDatabase(driver, dsn string) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch driver {
	case "sqlite":
		dialector = sqlite.Dialector{DriverName: "sqlite", DSN: dsn}
	case "mysql":
		dialector = mysql.Open(dsn)
	default:
		return nil, errors.New("DATABASE_DRIVER must be sqlite or mysql")
	}
	db, err := gorm.Open(dialector, &gorm.Config{Logger: logger.Default.LogMode(logger.Silent), TranslateError: true})
	if err != nil {
		return nil, err
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	if driver == "sqlite" {
		sqlDB.SetMaxOpenConns(1)
		if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
			sqlDB.Close()
			return nil, err
		}
	}
	if err := db.AutoMigrate(&user.User{}, &campaign.Campaign{}, &campaign.CampaignImage{}, &transaction.Transaction{}); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return db, nil
}
func main() {
	_ = godotenv.Load()
	if len(os.Getenv("JWT_SECRET")) < 32 {
		log.Fatal("Set JWT_SECRET to at least 32 random bytes")
	}
	driver := os.Getenv("DATABASE_DRIVER")
	if driver == "" {
		driver = "sqlite"
	}
	dsn := os.Getenv("DATABASE_DSN")
	if dsn == "" && driver == "sqlite" {
		dsn = "crowdfunding.db"
	}
	if dsn == "" {
		log.Fatal("Set DATABASE_DSN")
	}
	db, err := openDatabase(driver, dsn)
	if err != nil {
		log.Fatal("Database initialization failed")
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()
	address := os.Getenv("LISTEN_ADDR")
	if address == "" {
		address = "127.0.0.1:8080"
	}
	server := &http.Server{Addr: address, Handler: newRouter(db), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Crowdfunding demo listening on %s (no real payments)", address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
func newRouter(db *gorm.DB) *gin.Engine {
	us := user.NewService(user.NewRepository(db))
	cs := campaign.NewService(campaign.NewRepository(db))
	as := auth.NewService()
	ts := transaction.NewService(transaction.NewRepository(db), campaign.NewRepository(db))
	uh := handler.NewUserHandler(us, as)
	ch := handler.NewCampaignHandler(cs)
	th := handler.NewTransactionHandler(ts)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("X-Content-Type-Options", "nosniff")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
		origin := os.Getenv("CORS_ORIGIN")
		if origin != "" && c.GetHeader("Origin") == origin {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
			if c.Request.Method == http.MethodOptions {
				c.AbortWithStatus(204)
				return
			}
		}
		c.Next()
	})
	router.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok", "payment_mode": "demo"}) })
	api := router.Group("/api/v1")
	api.POST("/users", uh.RegisterUser)
	api.POST("/sessions", uh.Login)
	api.POST("/email_checkers", uh.CheckEmailAvaialability)
	api.GET("/campaigns", ch.GetCampaigns)
	api.GET("/campaigns/:id", ch.GetCampaign)
	private := api.Group("", authMiddleware(as, us))
	private.GET("/users/fetch", uh.FetchUser)
	private.POST("/campaigns", ch.CreateCampaign)
	private.PUT("/campaigns/:id", ch.UpdateCampaign)
	private.GET("/campaigns/:id/transactions", th.GetCampaignTransactions)
	private.GET("/transactions", th.GetUserTransactions)
	private.POST("/transactions", th.CreateTransaction)
	private.POST("/transactions/:id/confirm", th.ConfirmDemoPayment)
	return router
}
func authMiddleware(as auth.Service, us user.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		reject := func() { c.AbortWithStatusJSON(401, helper.APIresponse("Unauthorized", 401, "error", nil)) }
		parts := strings.Fields(c.GetHeader("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			reject()
			return
		}
		token, err := as.ValidateToken(parts[1])
		if err != nil || token == nil || !token.Valid {
			reject()
			return
		}
		claim, ok := token.Claims.(*auth.Claims)
		if !ok || claim.UserID <= 0 {
			reject()
			return
		}
		current, err := us.GetUserById(claim.UserID)
		if err != nil {
			reject()
			return
		}
		c.Set("currentUser", current)
		c.Next()
	}
}
