package postgres_repo

import (
	"BlogManagement/internal/model"
	"database/sql"
	"errors"
	"fmt"
)

type PostgresPostRepository struct {
	db *sql.DB

	// Подготовленные запросы
	createStmt        *sql.Stmt
	getByIdStmt       *sql.Stmt
	updateStmt        *sql.Stmt
	deleteStmt        *sql.Stmt
	listStmt          *sql.Stmt
	listPaginatedStmt *sql.Stmt
	countStmt         *sql.Stmt
}

func NewPostgresPostRepository(db *sql.DB) (*PostgresPostRepository, error) {
	repo := &PostgresPostRepository{db: db}

	var err error

	// Подготовка всех запросов
	repo.createStmt, err = db.Prepare("INSERT INTO posts (title, content, author_user_id, publish_at, state) VALUES ($1, $2, $3, $4, $5) RETURNING id")
	if err != nil {
		return nil, err
	}

	repo.getByIdStmt, err = db.Prepare("SELECT id, title, content, author_user_id, created_at, updated_at, publish_at, state FROM posts WHERE id = $1")
	if err != nil {
		return nil, err
	}

	repo.updateStmt, err = db.Prepare("UPDATE posts SET title = $1, content = $2, publish_at = $3, state = $4, updated_at = CURRENT_TIMESTAMP WHERE id = $5")
	if err != nil {
		return nil, err
	}

	repo.deleteStmt, err = db.Prepare("DELETE FROM posts WHERE id = $1")
	if err != nil {
		return nil, err
	}

	repo.listStmt, err = db.Prepare("SELECT id, title, content, author_user_id, state FROM posts")
	if err != nil {
		return nil, err
	}

	repo.listPaginatedStmt, err = db.Prepare("SELECT id, title, content, author_user_id, created_at, updated_at, publish_at, state FROM posts ORDER BY created_at DESC LIMIT $1 OFFSET $2")
	if err != nil {
		return nil, err
	}

	repo.countStmt, err = db.Prepare("SELECT COUNT(*) FROM posts")
	if err != nil {
		return nil, err
	}

	return repo, nil
}

// Close закрывает все подготовленные запросы
func (r *PostgresPostRepository) Close() error {
	var errs []error

	if r.createStmt != nil {
		if err := r.createStmt.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.getByIdStmt != nil {
		if err := r.getByIdStmt.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.updateStmt != nil {
		if err := r.updateStmt.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.deleteStmt != nil {
		if err := r.deleteStmt.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.listStmt != nil {
		if err := r.listStmt.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.listPaginatedStmt != nil {
		if err := r.listPaginatedStmt.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.countStmt != nil {
		if err := r.countStmt.Close(); err != nil {
			errs = append(errs, err)
		}
	}

	if len(errs) > 0 {
		return errs[0] // или можно вернуть составную ошибку
	}
	return nil
}

func (r *PostgresPostRepository) Create(post model.Post) (*model.Post, error) {
	row := r.createStmt.QueryRow(post.Title, post.Content, post.AuthorId, post.PublishAt, post.State)

	var id uint // или uint
	if err := row.Scan(&id); err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}
	post.Id = uint(id)
	return &post, nil
}

func (r *PostgresPostRepository) GetById(id uint) (*model.Post, error) {
	row := r.getByIdStmt.QueryRow(id)
	var post model.Post
	err := row.Scan(&post.Id, &post.Title, &post.Content, &post.AuthorId, &post.CreatedAt, &post.UpdatedAt, &post.PublishAt, &post.State)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get post by id %d: %w", id, err)
	}
	return &post, nil
}

func (r *PostgresPostRepository) Update(post model.Post) error {
	_, err := r.updateStmt.Exec(post.Title, post.Content, post.PublishAt, post.State, post.Id)
	return err
}

func (r *PostgresPostRepository) Delete(id uint) error {
	_, err := r.deleteStmt.Exec(id)
	return err
}

func (r *PostgresPostRepository) List() ([]model.Post, error) {
	rows, err := r.listStmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var post model.Post
		err := rows.Scan(&post.Id, &post.Title, &post.Content, &post.AuthorId, &post.State)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (r *PostgresPostRepository) GetAll(page, pageSize int) ([]model.Post, error) {

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize
	rows, err := r.listPaginatedStmt.Query(pageSize, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var post model.Post
		err := rows.Scan(&post.Id, &post.Title, &post.Content, &post.AuthorId, &post.CreatedAt, &post.UpdatedAt, &post.PublishAt, &post.State)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

func (r *PostgresPostRepository) GetPostsToPublish() ([]model.Post, error) {
	query := "SELECT id, title, content, author_user_id, created_at, updated_at, publish_at, state FROM posts WHERE state = 'DRAFT' AND publish_at <= CURRENT_TIMESTAMP"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []model.Post
	for rows.Next() {
		var post model.Post
		err := rows.Scan(&post.Id, &post.Title, &post.Content, &post.AuthorId, &post.CreatedAt, &post.UpdatedAt, &post.PublishAt, &post.State)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}
	return posts, nil
}

// GetCount возвращает общее количество постов в БД
func (r *PostgresPostRepository) GetCount() (int, error) {
	query := "SELECT COUNT(*) FROM posts"
	var count int
	err := r.db.QueryRow(query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get posts count: %w", err)
	}
	return count, nil
}
