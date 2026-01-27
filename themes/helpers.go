package themes

import "fmt"

func buildPlaceholder(idx int) string {
	return fmt.Sprintf("$%d", idx)
}
