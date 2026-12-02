package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/cmd/internal/ap"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/cmd/internal/auth"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/cmd/internal/ar"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/cmd/internal/model"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/cmd/internal/reports"
	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/cmd/internal/config"
)

func cors(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header().Set("Access-Control-Allow-Origin", origin)
		c.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
		c.Header().Set("Access-Control-Expose-Headers", "Content-Disposition")
		c.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PATCH")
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
	if err := db.AutoMigrate(&model.User{}, &model.ImportBatch{}, &model.ARTransaction{}, &model.APTransaction{}, &model.Reports{}); err != nil {
		log.Fatal(err)
	}
	auth.SeedAdmin(db, cfg.AdminEmail, cfg.AdminPassword)
	if err := os.MkdirAll("storage/uploads", 0o755); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	r.Use(cors(cfg.Origin))
	v1 := r.Group("/api/v1")
	v1.POST("/auth/login", auth.Login(db, cfg.JWTSecret))
	api := v1.Group("", auth.Require(db, cfg.JWTSecret))
	api.GET("/me", auth.Me(db))

	admin := api.Group("", auth.AdminOnly())
	admin.GET("/users", auth.ListUsers(db))
	admin.POST("/users", auth.CreateUser(db))
	admin.PATCH("/users/:id", auth.PatchUser(db))

	apH := ap.New(db)
	api.GET("/ap/template", apH.Template)
	api.POST("/ap/import/preview", apH.Preview)
	api.POST("/ap/import/commit", apH.Commit)
	api.GET("/ap", apH.List)
	api.GET("/ap/:id", apH.Detail)

	arH := ar.New(db)
	api.GET("/ar/template", arH.Template)
	api.POST("/ar/import/preview", arH.Preview)
	api.POST("/ar/import/commit", arH.Commit)
	api.GET("/ar", arH.List)
	api.GET("/ar/:id", arH.Detail)

	rp := reports.New(db)
	api.POST("/reports/profit-loss/generate", rp.Generate("profit-loss"))
	api.POST("/reports/forecast/generate", rp.Generate("forecast"))
	api.POST("/reports/cashflow/generate", rp.Generate("cashflow"))
	api.GET("/reports/:id", rp.Get)
	api.GET("/reports/:id/export", rp.Export)

	log.Fatal(r.Run(":" + cfg.Port))
}