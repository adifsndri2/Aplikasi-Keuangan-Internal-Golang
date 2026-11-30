package xl

import (
	"strings"
)

func PayStatus(s string) (status string, known bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
		case "paid" :
			return "Paid", true
		case "not paid" :
			return "Not Paid", true
		case  "" :
			return "", true
		}
		return "", false
	}
