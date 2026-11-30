package auth

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/adifsndri2/Aplikasi-Keuangan-Internal-Golang/tree/develop/cmd/internal/model"
)

type Claims struct {
	UID uint `json:"uid"`
	jwt.RegisteredClaims
}

func Login(db *gorm.DB, secret string) gin.HandlerFunc {
	return func (c *gin.Context){
		var in struct {
			Email string `json:"email"`
			Password string `json:"password"`
		}
		if c.ShouldBindJSON(&in) != nil {
			c.JSON(400, gin.H{"error": "Input Tidak Valid"})
			return
		}
		var u model.User
		err := db.Where ("email = ? AND is_active = ?", strings.ToLower(strings.TrimSpace(in.Email)), true).First(&u).Error 
		if err != nil ||bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(in.Password)) != nil {
			c.JSON(401, gin.H{"error" : "email atau password salah"})
			return
		}
		cl := Claims{UID: u.ID, RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(12 * time.Hour))}}
		tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, cl).SignedString([]byte(secret))
		if err != nil {
			c.JSON(500, gin.H{"error": "Gagal Membuat Token"})
			return	
		}
		c.JSON(200, gin.H{"token" : tok, "user" : u})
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
	return func(c *gin.Context) {
		if c.GetString("role") != "ADMIN" {
			c.AbortWithStatusJSON(403, gin.H{"error" : "hanya Admin"})
			return
		}
	}
}

func SeedAdmin(db *gorm.DB, email, password string) {
	var n int64
	db.Model(&model.User{}).Count(&n)
	if n > 0 || email == "" || password == "" {
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	db.Create(&model.User{Email : strings.ToLower(email), Name : "Administrator", PasswordHash : string(hash), Role : "ADMIN", IsActive : true})
}