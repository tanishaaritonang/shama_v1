package repository

import (
	"context"

	"github.com/JordanMarcelino/go-gin-starter/internal/entity"
	"github.com/jmoiron/sqlx"
)

type FileRepository interface {
	CreateFile(ctx context.Context, file *entity.File) (*entity.File, error)
	GetFileByID(ctx context.Context, id int64) (*entity.File, error)
	ListFiles(ctx context.Context, userID int64) ([]entity.File, error)
}

type fileRepository struct {
	db *sqlx.DB
}

func NewFileRepository(db *sqlx.DB) FileRepository {
	return &fileRepository{db: db}
}

func (r *fileRepository) CreateFile(ctx context.Context, file *entity.File) (*entity.File, error) {
	var createdFile entity.File
	query := `INSERT INTO files (name, path, size, mime_type, user_id) VALUES ($1, $2, $3, $4, $5) RETURNING id, name, path, size, mime_type, user_id, created_at`
	
	err := r.db.QueryRowxContext(ctx, query, file.Name, file.Path, file.Size, file.MimeType, file.UserID).Scan(
		&createdFile.ID, &createdFile.Name, &createdFile.Path, &createdFile.Size,
		&createdFile.MimeType, &createdFile.UserID, &createdFile.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &createdFile, nil
}

func (r *fileRepository) GetFileByID(ctx context.Context, id int64) (*entity.File, error) {
	var file entity.File
	query := `SELECT id, name, path, size, mime_type, user_id, created_at FROM files WHERE id = $1 LIMIT 1`
	
	err := r.db.QueryRowxContext(ctx, query, id).Scan(
		&file.ID, &file.Name, &file.Path, &file.Size,
		&file.MimeType, &file.UserID, &file.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	
	return &file, nil
}

func (r *fileRepository) ListFiles(ctx context.Context, userID int64) ([]entity.File, error) {
	var files []entity.File
	query := `SELECT id, name, path, size, mime_type, user_id, created_at FROM files WHERE user_id = $1 ORDER BY created_at DESC`
	
	rows, err := r.db.QueryxContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var file entity.File
		if err := rows.Scan(&file.ID, &file.Name, &file.Path, &file.Size,
			&file.MimeType, &file.UserID, &file.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	
	return files, nil
}
