package utils

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

func GenerateCode(itemName string) string {
	cleanName := strings.TrimSpace(strings.ToUpper(itemName))
	cleanName = strings.ReplaceAll(cleanName, " ", "-")

	// Strip any special characters (keep only A-Z, 0-9, and -)
	reg := regexp.MustCompile(`[^A-Z0-9-]`)
	cleanName = reg.ReplaceAllString(cleanName, "")

	// Format date as YYYY-MM-DD (Go requires "2006-01-02")
	createdAt := time.Now().Format("2006-01-02")

	// %s -> string
	// %d -> int
	// PRD- cleanName + createdAt
	return fmt.Sprintf("PRD-%s-%s", cleanName, createdAt)
}
