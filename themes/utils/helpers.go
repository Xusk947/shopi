package utils

import "fmt"

func BuildPlaceholder(idx int) string {
	return fmt.Sprintf("$%d", idx)
}
