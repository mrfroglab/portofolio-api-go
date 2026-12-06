package prompt

import (
	"context"

	"github.com/mrfroglab/portofolio-api-go/internal/db"
)

type fields struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	ImageURL    string `json:"imageUrl"`
	Visible     bool   `json:"visible"`
}

type entry struct {
	ID int `json:"id"`
	fields
}

type repository struct{ db db.DB }

const columns = `"id", "title", "description", "content", "imageUrl", "visible"`

func scan(row interface{ Scan(...any) error }) (entry, error) {
	var p entry
	err := row.Scan(&p.ID, &p.Title, &p.Description, &p.Content, &p.ImageURL, &p.Visible)
	return p, db.NotFound(err)
}

func (r repository) list(ctx context.Context, public bool) ([]entry, error) {
	query := `SELECT ` + columns + ` FROM "Prompt"`
	if public {
		query += ` WHERE "visible"`
	}
	rows, err := r.db.Query(ctx, query+` ORDER BY "id" DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []entry{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r repository) create(ctx context.Context, p fields) (entry, error) {
	return scan(r.db.QueryRow(ctx,
		`INSERT INTO "Prompt" ("title", "description", "content", "imageUrl", "visible")
		VALUES ($1, $2, $3, $4, $5) RETURNING `+columns,
		p.Title, p.Description, p.Content, p.ImageURL, p.Visible))
}

func (r repository) update(ctx context.Context, id int, p fields) (entry, error) {
	return scan(r.db.QueryRow(ctx,
		`UPDATE "Prompt" SET "title" = $1, "description" = $2, "content" = $3, "imageUrl" = $4, "visible" = $5
		WHERE "id" = $6 RETURNING `+columns,
		p.Title, p.Description, p.Content, p.ImageURL, p.Visible, id))
}

func (r repository) delete(ctx context.Context, id int) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM "Prompt" WHERE "id" = $1`, id)
	if err == nil && tag.RowsAffected() == 0 {
		return db.ErrNotFound
	}
	return err
}
