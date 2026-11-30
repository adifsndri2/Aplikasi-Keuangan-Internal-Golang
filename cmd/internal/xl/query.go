package xl

import (
	"strings"
	"time"
	
	"github.com/gin-gonic/gin"
)

func DateParam(c *gin.Context, name string) string {
	v := strings.TrimSpace(c.Query(name))
	if _, err := time.Parse("2006-01-02", v); err != nil {
		return ""
	}
	return v
}

func Like (s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.NewReplacer ("!", "!!", "%", "!%", "_", "!_").Replace(s)
	return "%" + s + "%"
}