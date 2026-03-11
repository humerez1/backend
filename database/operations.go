package database

import (
	"errors"
	"fmt"
	"strings"
	core "templates/models/shared"
	"time"

	"gorm.io/gorm"
)

var ValidMatchModes = []string{
	"equals",
	"lte",
	"gte",
	"contains",
	"notEquals",
	"in",
	"isNot",
}

// func ApplyWhere(matchmodel core.MatchModel, campo string, query *gorm.DB) {

func ApplyWhere(matchmodel core.MatchModel, campo string, query *gorm.DB) *gorm.DB {
	if matchmodel.Value != nil && matchmodel.Value != "" {
		var operator string
		switch matchmodel.MatchMode {
		case "lte":
			operator = " <= "
		case "gte":
			operator = " >= "
		case "contains":
			operator = " ~* "
		case "notEquals":
			operator = "!="
		case "isNot":
			operator = "!="
		case "in":
			switch v := matchmodel.Value.(type) {
			case []interface{}:
				if len(v) > 1 {
					operator = " in "
				} else if len(v) == 1 {
					operator = " = "
				}
			case []string:
				if len(v) > 1 {
					operator = " in "
				} else if len(v) == 1 {
					operator = " = "
				}
			case []int:
				if len(v) > 1 {
					operator = " in "
				} else if len(v) == 1 {
					operator = " = "
				}
			}
			// slice, ok := matchmodel.Value.([]interface{})
			// if ok && len(slice) > 1 {
			// 	operator = " in "
			// } else if ok && len(slice) == 1 {
			// 	operator = " = "
			// }
		default:
			operator = " = "
		}
		if operator != "" {
			switch v := matchmodel.Value.(type) {
			case int, float32, float64:
				if v != 0 {
					query.Where(fmt.Sprintf("%s %s ?", campo, operator), v)
				}
			case *int, *float32, *float64:
				if v != nil {
					query.Where(fmt.Sprintf("%s %s ?", campo, operator), v)
				}
			case string:
				if v != "" {
					query.Where(fmt.Sprintf("%s %s ?", campo, operator), v)
				}
			case *string:
				if v != nil {
					query.Where(fmt.Sprintf("%s %s ?", campo, operator), *v)
				}
			case []interface{}, []string, []int:
				// Manejar arrays directamente
				query.Where(fmt.Sprintf("%s %s ?", campo, operator), v)
			default:
				query.Where(fmt.Sprintf("%s %s ?", campo, operator), v)
			}
			// query.Where(fmt.Sprintf("%s %s ?", campo, operator), matchmodel.Value)
		}
	}
	return query
}

func ApplyWhereDate(matchmodel core.MatchModel, campo string, query *gorm.DB) {
	if matchmodel.Value == nil {
		return
	}

	dateStr, ok := matchmodel.Value.(string)
	if !ok || strings.TrimSpace(dateStr) == "" {
		fmt.Println("El valor no es una cadena de texto válida para fecha")
		return
	}

	const layout = "2006-01-02"
	dateParsed, err := time.Parse(layout, dateStr)
	if err != nil {
		fmt.Println("Error al parsear la fecha:", err)
		return
	}

	var operator string
	switch matchmodel.MatchMode {
	case "lte":
		operator = "<="
	case "gte":
		operator = ">="
	case "contains":
		operator = "~*"
	case "notEquals", "isNot":
		operator = "!="
	default:
		operator = "="
	}

	*query = *query.Where(fmt.Sprintf("DATE(%s) %s ?", campo, operator), dateParsed.Format(layout))
}

func ApplyHaving(matchmodel core.MatchModel, campo string, query *gorm.DB) {
	if matchmodel.Value != nil && matchmodel.Value != "" {
		var operator string
		switch matchmodel.MatchMode {
		case "lte":
			operator = " <= "
		case "gte":
			operator = " >= "
		case "contains":
			operator = " ~* "
		case "notEquals":
			operator = "!="
		case "isNot":
			operator = "!="
		case "in":
			slice, ok := matchmodel.Value.([]interface{})
			if ok && len(slice) > 1 {
				operator = " in "
			} else if ok && len(slice) == 1 {
				operator = " = "
			}
		default:
			operator = " = "
		}
		if operator != "" {
			query.Having(fmt.Sprintf("%s %s ?", campo, operator), matchmodel.Value)
		}
	}
}
func ApplyWhereStr(operator string, campo string, value interface{}, query *gorm.DB) {
	if operator != "" {
		switch operator {
		case "<=", ">=", "=", ">", "<", "~*":
			query.Where(fmt.Sprintf("%s %s ?", campo, operator), value)
		}
	}
}

func ValidateMatchMode(matchMode core.MatchModel, fieldName string) error {
	// Caso 1: MatchMode vacío
	if matchMode.MatchMode == "" {
		// Si MatchMode está vacío, Value debe ser vacío, nulo o array vacío
		switch v := matchMode.Value.(type) {
		case nil:
			return nil
		case string:
			if v == "" {
				return nil
			}
		case []interface{}:
			if len(v) == 0 {
				return nil
			}
		}
		return fmt.Errorf("when match mode is empty for %s, value must be empty, null or empty array", fieldName)
	}

	// Caso 2: MatchMode con datos pero Value vacío
	if matchMode.MatchMode != "" {
		switch v := matchMode.Value.(type) {
		case nil:
			return fmt.Errorf("value cannot be null for %s when match mode is %s",
				fieldName, matchMode.MatchMode)
		case string:
			if v == "" {
				return fmt.Errorf("value cannot be empty string for %s when match mode is %s",
					fieldName, matchMode.MatchMode)
			}
		case []interface{}:
			if len(v) == 0 {
				return fmt.Errorf("value cannot be empty array for %s when match mode is %s",
					fieldName, matchMode.MatchMode)
			}
		case int:
			if v == 0 {
				return fmt.Errorf("value cannot be zero for %s when match mode is %s",
					fieldName, matchMode.MatchMode)
			}
		case float64:
			if v == 0.0 {
				return fmt.Errorf("value cannot be zero for %s when match mode is %s",
					fieldName, matchMode.MatchMode)
			}
		}
	}

	// Validar que el modo sea válido
	modeIsValid := false
	for _, validMode := range ValidMatchModes {
		if matchMode.MatchMode == validMode {
			modeIsValid = true
			break
		}
	}

	if !modeIsValid {
		return fmt.Errorf("invalid match mode for %s. Accepted modes are: %s",
			fieldName,
			strings.Join(ValidMatchModes, ", "))
	}

	// Resto de validaciones específicas por tipo...
	switch matchMode.MatchMode {
	case "lte", "gte":
		if _, ok := matchMode.Value.(float64); !ok {
			if _, ok := matchMode.Value.(int); !ok {
				return fmt.Errorf("value for %s with mode %s must be a number",
					fieldName, matchMode.MatchMode)
			}
		}
	case "in":
		if arr, ok := matchMode.Value.([]interface{}); !ok || len(arr) == 0 {
			return fmt.Errorf("value for %s with mode 'in' must be a non-empty array",
				fieldName)
		}
	case "contains", "notEquals", "isNot":
		switch v := matchMode.Value.(type) {
		case string:
			if v == "" {
				return fmt.Errorf("value for %s with mode '%s' cannot be empty",
					fieldName, matchMode.MatchMode)
			}
		case int, float64:
			// Ya validado arriba que no sea cero
		default:
			return fmt.Errorf("value for %s with mode '%s' must be string or number",
				fieldName, matchMode.MatchMode)
		}
	}

	return nil
}

func ValidateSortField(sortFields []core.SortField, columnMap map[string]string) error {
	// Si el array está vacío, es válido (no hay ordenamiento)
	if len(sortFields) == 0 {
		return nil
	}

	// Verificar cada objeto en el array
	for _, sortField := range sortFields {
		// Validar campo field
		if sortField.Field == "" {
			return errors.New("field property cannot be empty")
		}

		// Validar campo order
		if sortField.Order != 1 && sortField.Order != -1 {
			return errors.New("order property must be 1 (ASC) or -1 (DESC)")
		}

		// Verificar si el campo existe en columnMap
		if _, exists := columnMap[sortField.Field]; !exists {
			validFields := make([]string, 0, len(columnMap))
			for k := range columnMap {
				validFields = append(validFields, k)
			}
			return fmt.Errorf("invalid sort field '%s'. Valid fields are: %s",
				sortField.Field,
				strings.Join(validFields, ", "))
		}
	}

	return nil
}
