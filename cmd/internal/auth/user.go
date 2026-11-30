package auth

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/cmd/internal/model"
)

func Me(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var u model.User
		db.First(&u, c.GetUint("uid"))
		c.JSON(200,u)
	}
}

func ListUsers(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var us []model.User
		db.Order("id").Find(&us)
		c.JSON(200, us)
	}
}

func CreateUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Name string `json:"name"`
			Email string `json:"email"`
			Password string `json:"password"`
			Role string `json:"role"`
		}
		if c.ShouldBindJSON(&in) != nil || !strings.Contains(in.Email, "@") || len(in.Password) < 8 {
			c.JSON(400, gin.H{"error" : "Email valid dan password minimal 8 karakter serta wajib diisi"})
			return
		}
		if in.Role != "ADMIN" {
			in.Role = "USER"
		}

		hash, _ := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		u := model.User{
			Email: strings.ToLower(strings.TrimSpace(in.Email)),
			Name: in.Name,
			PasswordHash: string(hash),
			Role: in.Role,
			IsActive: true,
		}
		if db.Create(&u).Error != nil {
			c.JSON(409, gin.H{"error" : "email sudah terdaftar"})
			return
		}
		c.JSON(201,u)
	}
}

func PatchUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Param("id") == strconv.FormatUint(uint64(c.GetUint("uid")), 10){
			c.JSON(400, gin.H{"error" : "tidak bisa mengubah akun sendiri"})
		return
		}
		var in struct {
			Role *string `json:"role"`
			IsActive *bool `json:"is_active"`
		}
		if c.ShouldBind(&in) != nil {
			c.JSON(400, gin.H{"error" : "input tidak valid"})
			return
		}
		upd := map[string]any{}
		if in.Role != nil && (*in.Role == "ADMIN" || *in.Role == "USER") {
			upd["role"] = *in.Role
		}
		if in.IsActive != nil {
			upd["is_active"] = *in.IsActive
		}
		if len(upd) == 0 {
			c.JSON(400, gin.H{"error" : "tidak ada perubahan"})
			return
		}
		res := db.Model(&model.User{}).Where("id = ?", c.Param("id")).Updates(upd)
		if res.RowsAffected == 0 {
			c.JSON(404, gin.H{"error" : "user tidak ditemukan"})
			return
		}
		c.Status(204)
	}
}
	