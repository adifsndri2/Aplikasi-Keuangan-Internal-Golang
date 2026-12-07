package auth

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/model"
)

var (
	errCurrentPassword   = errors.New("password saat ini salah")
	errPasswordTooShort  = errors.New("password baru minimal 8 karakter")
	errPasswordTooLong   = errors.New("password baru maksimal 72 byte")
	errPasswordUnchanged = errors.New("password baru harus berbeda dari password saat ini")
)

func hashPasswordChange(currentHash, currentPassword, newPassword string) (string, error) {
	if len(newPassword) < 8 {
		return "", errPasswordTooShort
	}
	if len([]byte(newPassword)) > 72 {
		return "", errPasswordTooLong
	}
	if bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(currentPassword)) != nil {
		return "", errCurrentPassword
	}
	if bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(newPassword)) == nil {
		return "", errPasswordUnchanged
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func ChangePassword(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			CurrentPassword string `json:"current_password"`
			NewPassword     string `json:"new_password"`
		}
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "input tidak valid"})
			return
		}

		var u model.User
		if err := db.First(&u, c.GetUint("uid")).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "user tidak ditemukan"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca akun"})
			return
		}

		hash, err := hashPasswordChange(u.PasswordHash, in.CurrentPassword, in.NewPassword)
		if err != nil {
			if errors.Is(err, errCurrentPassword) || errors.Is(err, errPasswordTooShort) ||
				errors.Is(err, errPasswordTooLong) || errors.Is(err, errPasswordUnchanged) {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membuat password baru"})
			return
		}

		result := db.Model(&u).Update("password_hash", hash)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan password baru"})
			return
		}
		if result.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "user tidak ditemukan"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func Me(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var u model.User
		db.First(&u, c.GetUint("uid"))
		c.JSON(200, u)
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
			Name     string `json:"name"`
			Email    string `json:"email"`
			Password string `json:"password"`
			Role     string `json:"role"`
		}
		if c.ShouldBindJSON(&in) != nil || !strings.Contains(in.Email, "@") || len(in.Password) < 8 {
			c.JSON(400, gin.H{"error": "Email valid dan password minimal 8 karakter serta wajib diisi"})
			return
		}
		if in.Role != "ADMIN" {
			in.Role = "USER"
		}

		hash, _ := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		u := model.User{
			Email:        strings.ToLower(strings.TrimSpace(in.Email)),
			Name:         in.Name,
			PasswordHash: string(hash),
			Role:         in.Role,
			IsActive:     true,
		}
		if db.Create(&u).Error != nil {
			c.JSON(409, gin.H{"error": "email sudah terdaftar"})
			return
		}
		c.JSON(201, u)
	}
}

func PatchUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Param("id") == strconv.FormatUint(uint64(c.GetUint("uid")), 10) {
			c.JSON(400, gin.H{"error": "tidak bisa mengubah akun sendiri"})
			return
		}
		var in struct {
			Role     *string `json:"role"`
			IsActive *bool   `json:"is_active"`
		}
		if c.ShouldBind(&in) != nil {
			c.JSON(400, gin.H{"error": "input tidak valid"})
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
			c.JSON(400, gin.H{"error": "tidak ada perubahan"})
			return
		}
		res := db.Model(&model.User{}).Where("id = ?", c.Param("id")).Updates(upd)
		if res.RowsAffected == 0 {
			c.JSON(404, gin.H{"error": "user tidak ditemukan"})
			return
		}
		c.Status(204)
	}
}
