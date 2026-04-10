package postgres_repo

import (
	"BlogManagement/internal/model"
	"database/sql"
)

type PostgresCommentRepository struct {
	db *sql.DB

	// Подготовленные запросы
	createStmt      *sql.Stmt
	getByPostIdStmt *sql.Stmt
	getByIdStmt     *sql.Stmt
	updateStmt      *sql.Stmt
	deleteStmt      *sql.Stmt
}

func NewPostgresCommentRepository(db *sql.DB) (*PostgresCommentRepository, error) {
	repo := &PostgresCommentRepository{db: db}

	var err error

	// Подготовка всех запросов
	repo.createStmt, err = db.Prepare("INSERT INTO comments (content, post_id, author_user_id) VALUES ($1, $2, $3)")
	if err != nil {
		return nil, err
	}

	repo.getByPostIdStmt, err = db.Prepare("SELECT id, content, post_id, author_user_id FROM comments WHERE post_id = $1")
	if err != nil {
		return nil, err
	}

	repo.getByIdStmt, err = db.Prepare("SELECT id, content, post_id, author_user_id FROM comments WHERE id = $1")
	if err != nil {
		return nil, err
	}

	repo.updateStmt, err = db.Prepare("UPDATE comments SET content = $1 WHERE id = $2")
	if err != nil {
		return nil, err
	}

	repo.deleteStmt, err = db.Prepare("DELETE FROM comments WHERE id = $1")
	if err != nil {
		return nil, err
	}

	return repo, nil
}

// Close закрывает все подготовленные запросы
func (r *PostgresCommentRepository) Close() error {
	var errs []error

	if r.createStmt != nil {
		if err := r.createStmt.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.getByPostIdStmt != nil {
		if err := r.getByPostIdStmt.Close(); err != nil {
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

	if len(errs) > 0 {
		return errs[0] // или можно вернуть составную ошибку
	}
	return nil
}

func (r *PostgresCommentRepository) Create(comment model.Comment) error {
	_, err := r.createStmt.Exec(comment.Content, comment.PostId, comment.AuthorId)
	return err
}

func (r *PostgresCommentRepository) GetByPostId(postId uint) (*[]model.Comment, error) {
	rows, err := r.getByPostIdStmt.Query(postId)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []model.Comment
	for rows.Next() {
		var comment model.Comment
		err := rows.Scan(&comment.Id, &comment.Content, &comment.PostId, &comment.AuthorId)
		if err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	// Проверка на ошибки после итерации
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return &comments, nil
}

func (r *PostgresCommentRepository) GetById(id uint) (*model.Comment, error) {
	row := r.getByIdStmt.QueryRow(id)
	var comment model.Comment
	err := row.Scan(&comment.Id, &comment.Content, &comment.PostId, &comment.AuthorId)
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

func (r *PostgresCommentRepository) Update(comment model.Comment) error {
	_, err := r.updateStmt.Exec(comment.Content, comment.Id)
	return err
}

func (r *PostgresCommentRepository) Delete(id uint) error {
	_, err := r.deleteStmt.Exec(id)
	return err
}
