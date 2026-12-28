package persistence

import (
	"fmt"

	"gorm.io/gorm"
)

const whereID = "id = ?"

// findPage counts the rows of a query and reads one page of them, with the given relations.
func findPage[T any](query *gorm.DB, entity EntityType, sort, order string, page, pageSize int, relations ...string) ([]T, int64, error) {
	var total int64
	query = query.Session(&gorm.Session{})
	if err := query.Model(new(T)).Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("error counting %s records: %w", entity, err)
	}

	column, raw, err := BuildOrderClause(entity, sort, order)
	if err != nil {
		return nil, 0, fmt.Errorf("error building sort clause: %w", err)
	}
	if raw != "" {
		query = query.Order(raw)
	} else {
		query = query.Order(column)
	}
	for _, relation := range relations {
		query = query.Preload(relation)
	}

	// The ID settles the ties, so that no row appears in two pages
	var rows []T
	if err := query.Order("id").Offset(page * pageSize).Limit(pageSize).Find(&rows).Error; err != nil {
		return nil, 0, fmt.Errorf("error fetching %s records: %w", entity, err)
	}
	return rows, total, nil
}

// whereOptional filters by a column when there is a value.
func whereOptional(query *gorm.DB, column string, value *uint64) *gorm.DB {
	if value == nil {
		return query
	}
	return query.Where(column+" = ?", *value)
}
