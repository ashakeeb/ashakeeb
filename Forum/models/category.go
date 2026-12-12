package models

import "database/sql"

type Category struct {
	ID   int
	Name string
}

func GetAllCategories(db *sql.DB) ([]Category, error) {
	query := `SELECT id, name FROM categories ORDER BY name`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category

	for rows.Next() {
		var category Category

		err := rows.Scan(&category.ID, &category.Name)
		if err != nil {
			return nil, err
		}

		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return categories, nil
}
