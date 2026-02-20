package core

import "fmt"

// formatVectorForPG returns a string suitable for PostgreSQL vector(768) (e.g. "[0.1,0.2,...]").
func formatVectorForPG(vec []float32) string {
	if len(vec) == 0 {
		return "[]"
	}
	b := make([]byte, 0, len(vec)*8+2)
	b = append(b, '[')
	for i, v := range vec {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, fmt.Sprintf("%g", v)...)
	}
	b = append(b, ']')
	return string(b)
}
