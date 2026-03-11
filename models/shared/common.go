package core

import "fmt"

func SortStrQuery(field string, typeOrder int) string {
	if typeOrder == 1 {
		return fmt.Sprintf("%s asc", field)
	}
	if typeOrder == -1 {
		return fmt.Sprintf("%s desc", field)
	}
	return ""
}
