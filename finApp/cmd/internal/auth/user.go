package auth

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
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
		if c.ShouldBindJSON(&in) != nil || !strings.Contains(strings.TrimSpace(in.Email), "@") {
			c.JSON(400, gin.H{"error": "Email valid dan password minimal 8 karakter serta wajib diisi"})
			return
		}
		hash, err := hashUserPassword(in.Password)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		role := strings.ToUpper(strings.TrimSpace(in.Role))
		if !IsValidRole(role) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "role tidak valid"})
			return
		}

		u := model.User{
			Email:        strings.ToLower(strings.TrimSpace(in.Email)),
			Name:         in.Name,
			PasswordHash: hash,
			Role:         role,
			IsActive:     true,
		}
		if db.Create(&u).Error != nil {
			c.JSON(409, gin.H{"error": "email sudah terdaftar"})
			return
		}
		c.JSON(201, u)
	}
}

func hashUserPassword(password string) (string, error) {
	if len(password) < 8 {
		return "", errPasswordTooShort
	}
	if len([]byte(password)) > 72 {
		return "", errPasswordTooLong
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func PatchUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id user tidak valid"})
			return
		}
		if id == uint64(c.GetUint("uid")) {
			c.JSON(400, gin.H{"error": "tidak bisa mengubah akun sendiri"})
			return
		}
		var in struct {
			Name     *string `json:"name"`
			Email    *string `json:"email"`
			Password *string `json:"password"`
			Role     *string `json:"role"`
			IsActive *bool   `json:"is_active"`
		}
		if c.ShouldBindJSON(&in) != nil {
			c.JSON(400, gin.H{"error": "input tidak valid"})
			return
		}
		updates := map[string]any{}
		if in.Name != nil {
			name := strings.TrimSpace(*in.Name)
			if len(name) > 100 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "nama maksimal 100 karakter"})
				return
			}
			updates["name"] = name
		}
		if in.Email != nil {
			email := strings.ToLower(strings.TrimSpace(*in.Email))
			if !strings.Contains(email, "@") || len(email) > 120 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "email tidak valid"})
				return
			}
			updates["email"] = email
		}
		if in.Password != nil && *in.Password != "" {
			hash, err := hashUserPassword(*in.Password)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			updates["password_hash"] = hash
		}
		if in.Role != nil {
			role := strings.ToUpper(strings.TrimSpace(*in.Role))
			if !IsValidRole(role) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "role tidak valid"})
				return
			}
			updates["role"] = role
		}
		if in.IsActive != nil {
			updates["is_active"] = *in.IsActive
		}
		if len(updates) == 0 {
			c.JSON(400, gin.H{"error": "tidak ada perubahan"})
			return
		}
		res := db.Model(&model.User{}).Where("id = ?", id).Updates(updates)
		if res.Error != nil {
			var pgErr *pgconn.PgError
			if errors.As(res.Error, &pgErr) && pgErr.Code == "23505" {
				c.JSON(http.StatusConflict, gin.H{"error": "email sudah terdaftar"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menyimpan perubahan user"})
			return
		}
		if res.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "user tidak ditemukan"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}

func DeleteUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 64)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id user tidak valid"})
			return
		}
		if id == uint64(c.GetUint("uid")) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "tidak bisa menghapus akun sendiri"})
			return
		}

		var user model.User
		if err := db.First(&user, id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "user tidak ditemukan"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal membaca user"})
			return
		}
		if user.Role == "ADMIN" {
			var adminCount int64
			if err := db.Model(&model.User{}).Where("role = ? AND is_active = ?", "ADMIN", true).Count(&adminCount).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal memeriksa akun admin"})
				return
			}
			if adminCount <= 1 {
				c.JSON(http.StatusConflict, gin.H{"error": "admin terakhir tidak bisa dihapus"})
				return
			}
		}

		result := db.Delete(&user)
		if result.Error != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "gagal menghapus user"})
			return
		}
		if result.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "user tidak ditemukan"})
			return
		}
		c.Status(http.StatusNoContent)
	}
}
