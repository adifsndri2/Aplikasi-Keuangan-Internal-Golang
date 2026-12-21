package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/ap"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/ar"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/auth"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/config"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/model"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/reports"
)

func cors(origin string) gin.HandlerFunc {
	allowedOrigins := make(map[string]struct{})
	for _, allowed := range strings.Split(origin, ",") {
		if allowed = strings.TrimSpace(allowed); allowed != "" {
			allowedOrigins[allowed] = struct{}{}
		}
	}

	return func(c *gin.Context) {
		requestOrigin := c.GetHeader("Origin")
		if _, ok := allowedOrigins[requestOrigin]; ok {
			c.Header("Access-Control-Allow-Origin", requestOrigin)
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Expose-Headers", "Content-Disposition")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func main() {
	cfg := config.Load()
	db, err := gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.ImportBatch{}, &model.APTransaction{}, &model.ARTransaction{}, &model.Report{}); err != nil {
		log.Fatal(err)
	}

	if err := auth.SeedAdmin(db, cfg.AdminEmail, cfg.AdminPassword, cfg.AdminPasswordSync); err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll("storage/uploads", 0o755); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	r.Use(cors(cfg.Origin))
	v1 := r.Group("/api/v1")
	v1.POST("/auth/login", auth.Login(db, cfg.JWTSecret))
	api := v1.Group("", auth.Require(db, cfg.JWTSecret))
	api.GET("/me", auth.Me(db))
	api.PATCH("/me/password", auth.ChangePassword(db))

	admin := api.Group("", auth.AdminOnly())
	admin.GET("/users", auth.ListUsers(db))
	admin.POST("/users", auth.CreateUser(db))
	admin.PATCH("/users/:id", auth.PatchUser(db))
	admin.DELETE("/users/:id", auth.DeleteUser(db))

	apH := ap.New(db)
	apGroup := api.Group("", auth.RequireRoles(auth.RoleAdmin, auth.RolePurchasing))
	apGroup.GET("/ap/template", apH.Template)
	apGroup.POST("/ap/import/preview", apH.Preview)
	apGroup.POST("/ap/import/commit", apH.Commit)
	apGroup.GET("/ap", apH.List)
	apGroup.GET("/ap/:id", apH.Detail)

	arH := ar.New(db)
	arGroup := api.Group("", auth.RequireRoles(auth.RoleAdmin, auth.RoleAccounting))
	arGroup.GET("/ar/template", arH.Template)
	arGroup.POST("/ar/import/preview", arH.Preview)
	arGroup.POST("/ar/import/commit", arH.Commit)
	arGroup.GET("/ar", arH.List)
	arGroup.GET("/ar/:id", arH.Detail)

	rp := reports.New(db)
	forecastGroup := api.Group("", auth.RequireRoles(auth.RoleAdmin, auth.RolePurchasing, auth.RoleAccounting))
	forecastGroup.POST("/reports/forecast/generate", rp.Generate("forecast"))
	forecastGroup.GET("/reports/:id", rp.Get)
	forecastGroup.GET("/reports/:id/export", rp.Export)

	admin.POST("/reports/profit-loss/generate", rp.Generate("profit-loss"))
	admin.POST("/reports/cashflow/generate", rp.Generate("cashflow"))

	log.Fatal(r.Run(":" + cfg.Port))
}
