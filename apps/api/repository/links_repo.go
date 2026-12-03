package repository

import (
	"context"
	"database/sql"

	"github.com/Darinson16/links_project/apps/api/models"
)

type LinkRepository struct {
	db *sql.DB
}

func NewLinksRepository(db *sql.DB) models.LinksInput {
	return &LinkRepository{db: db}
}

func (r *LinkRepository) GetAll(ctx context.Context) (*[]models.Links, error) {
	var links []models.Links
	query := "SELECT * FROM links"
	rows, err := r.db.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}

	defer rows.Close()
	for rows.Next() {
		var link models.Links
		if err := rows.Scan(&link.Id, &link.Name, &link.LinkUrl, &link.CategoryId); err != nil {
			return nil, err
		}
		links = append(links, link)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &links, nil
}

func (r *LinkRepository) GetById(ctx context.Context, id int32) (*models.Links, error) {
	var link models.Links

	query := "SELECT * FROM links WHERE id = ?"
	row := r.db.QueryRowContext(ctx, query, id)
	if err := row.Scan(&link.Id, &link.Name, &link.LinkUrl, &link.CategoryId); err != nil {
		if err == sql.ErrNoRows {
			return nil, err
		}
		return nil, err
	}

	if err := row.Err(); err != nil {
		return nil, err
	}

	return &link, nil
}

func (r *LinkRepository) Create(ctx context.Context, entity *models.Links) (int64, error) {
	query := "INSERT INTO links(name, link_url, categoryId) VALUE (?, ?, ?)"
	stmt, err := r.db.PrepareContext(ctx, query)

	if err != nil {
		return 0, err
	}

	defer stmt.Close()

	result, err := stmt.Exec(entity.Name, entity.LinkUrl, entity.CategoryId)

	if err != nil {
		return 0, err
	}

	insertedId, err := result.LastInsertId()

	if err != nil {
		return 0, err
	}

	return insertedId, nil
}

func (r *LinkRepository) Update(ctx context.Context, entity *models.Links, id int32) (*models.Links, error) {
	query := "UPDATE links SET name = ?, link_url = ?, category_id = ? WHERE id = ?"
	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}

	defer stmt.Close()
	result, err := stmt.Exec(entity.Name, entity.LinkUrl, entity.CategoryId)
	if err != nil {
		return nil, err
	}

	insertedId, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	link, err := r.GetById(ctx, int32(insertedId))
	if err != nil {
		return nil, err
	}

	return link, err
}

func (r *LinkRepository) Delete(ctx context.Context, id int32) error {
	query := "DELETE FROM links WHERE id = ?"

	stmt, err := r.db.PrepareContext(ctx, query)
	if err != nil {
		return err
	}

	defer stmt.Close()
	_, err = stmt.ExecContext(ctx, id)

	return err
}
