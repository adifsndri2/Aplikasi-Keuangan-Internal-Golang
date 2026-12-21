package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/finApp/cmd/internal/model"
)

const (
	RoleAdmin      = "ADMIN"
	RolePurchasing = "PURCHASING"
	RoleAccounting = "ACCOUNTING"
)

func IsValidRole(role string) bool {
	switch role {
	case RoleAdmin, RolePurchasing, RoleAccounting:
		return true
	default:
		return false
	}
}

type Claims struct {
	UID uint `json:"uid"`
	jwt.RegisteredClaims
}

func Login(db *gorm.DB, secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in struct {
			Email    string `json:"email"`
			Password string `json:"password"`
		}
		if c.ShouldBindJSON(&in) != nil {
			c.JSON(400, gin.H{"error": "Input Tidak Valid"})
			return
		}
		var u model.User
		err := db.Where("email = ? AND is_active = ?", strings.ToLower(strings.TrimSpace(in.Email)), true).First(&u).Error
		if err != nil || bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
			c.JSON(401, gin.H{"error": "email atau password salah"})
			return
		}
		cl := Claims{UID: u.ID, RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(12 * time.Hour))}}
		tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, cl).SignedString([]byte(secret))
		if err != nil {
			c.JSON(500, gin.H{"error": "Gagal Membuat Token"})
			return
		}
		c.JSON(200, gin.H{"token": tok, "user": u})
	}
}

func Require(db *gorm.DB, secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		var cl Claims
		t, err := jwt.ParseWithClaims(raw, &cl, func(t *jwt.Token) (any, error) {
			return []byte(secret), nil
		}, jwt.WithValidMethods([]string{"HS256"}))
		if !ok || err != nil || !t.Valid {
			c.AbortWithStatusJSON(401, gin.H{"error": "Token Tidak Valid"})
			return
		}
		var u model.User
		if db.First(&u, cl.UID).Error != nil || !u.IsActive {
			c.AbortWithStatusJSON(401, gin.H{"error": "Token Tidak Valid"})
			return
		}
		c.Set("uid", u.ID)
		c.Set("role", u.Role)
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return RequireRoles(RoleAdmin)
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}
	return func(c *gin.Context) {
		if _, ok := allowed[c.GetString("role")]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "akses ditolak untuk role ini"})
			return
		}
		c.Next()
	}
}

func SeedAdmin(db *gorm.DB, email, password string, syncPassword bool) error {
	if syncPassword && (email == "" || password == "") {
		return errors.New("ADMIN_EMAIL dan ADMIN_PASSWORD wajib diisi saat ADMIN_PASSWORD_SYNC=true")
	}
	if email == "" {
		return nil
	}

	email = strings.ToLower(strings.TrimSpace(email))
	var existing model.User
	err := db.Where("email = ?", email).First(&existing).Error
	if err == nil {
		updates := map[string]any{"role": "ADMIN"}
		if !syncPassword {
			return db.Model(&existing).Updates(updates).Error
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		updates["password_hash"] = string(hash)
		return db.Model(&existing).Updates(updates).Error
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	if password == "" {
		return nil
	}

	var count int64
	if err := db.Model(&model.User{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		if syncPassword {
			return fmt.Errorf("ADMIN_EMAIL %q tidak ditemukan di database", email)
		}
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return db.Create(&model.User{Email: email, Name: "Administrator", PasswordHash: string(hash), Role: "ADMIN", IsActive: true}).Error
}
