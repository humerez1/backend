package database

import (
	"errors"
	core "templates/models/shared"

	"gorm.io/gorm"
)

func ProcessOrder(sort []core.SortField, columnMap map[string]string, query *gorm.DB) error {
	if len(sort) > 0 {
		for _, sf := range sort {
			column, ok := columnMap[sf.Field]
			if ok {
				str := core.SortStrQuery(column, sf.Order)
				if str != "" {
					query = query.Order(str)
				}
			} else if sf.Field != "" {
				return errors.New("column dont sorteable " + sf.Field)
			}
		}
	}
	return nil
}
