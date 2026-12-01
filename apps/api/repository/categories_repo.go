package repository

import (
	"context"
	"database/sql"

	"github.com/Darinson16/links_project/apps/api/models"
)

type CategoriesRepository struct {
	db *sql.DB
}

func NewCategoriesRepository(db *sql.DB) models.CategoriesInput {
	return &CategoriesRepository{db: db}
}

func (r *CategoriesRepository) GetAll(ctx context.Context) (*[]models.Categories, error) {
	var categories []models.Categories
	query := "SELECT * FROM categories"
	rows, err := r.db.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	for rows.Next() {
		var category models.Categories
		if err := rows.Scan(&category.Id, &category.Name); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &categories, nil
}

func (r *CategoriesRepository) GetById(ctx context.Context, id int32) (*models.Categories, error) {
	var category models.Categories

	query := "SELECT * FROM categories WHERE id = ?"
	row := r.db.QueryRowContext(ctx, query, id)
	if err := row.Scan(&category.Id, &category.Name); err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return &category, nil
}

func (r *CategoriesRepository) Create(ctx context.Context, category *models.Categories) (int64, error) {
	query := "INSERT INTO categories(name) VALUE (?)"
	stmt, err := r.db.PrepareContext(ctx, query)

	if err != nil {
		return 0, err
	}

	defer stmt.Close()
	result, err := stmt.Exec(category.Name)
	if err != nil {
		return 0, err
	}

	insertedId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return insertedId, nil
}

func (r *CategoriesRepository) Update(ctx context.Context, category *models.Categories, id int32) (*models.Categories, error) {
	query := "UPDATE categories SET name = ? WHERE id = ?"
	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}

	defer stmt.Close()
	result, err := stmt.Exec(category.Name)
	if err != nil {
		return nil, err
	}

	insertedId, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	category, err = r.GetById(ctx, int32(insertedId))
	if err != nil {
		return nil, err
	}

	return category, err
}

func (r *CategoriesRepository) Delete(ctx context.Context, id int32) error {
	query := "DELETE FROM categories WHERE id = ?"

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return err
	}

	defer stmt.Close()
	_, err = stmt.ExecContext(ctx, id)

	return err
}
