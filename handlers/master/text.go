package master

import (
	"fmt"
	"strconv"
)

func formatFloat(value float64) string { return strconv.FormatFloat(value, 'f', -1, 64) }
func toString(value any) string        { return fmt.Sprint(value) }
