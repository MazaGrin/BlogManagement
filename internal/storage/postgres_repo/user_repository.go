package postgres_repo

import (
	"BlogManagement/internal/model"
	"database/sql"
	"errors"
)

type PostgresUserRepository struct {
	db *sql.DB

	// Подготовленные запросы
	createStmt     *sql.Stmt
	getByEmailStmt *sql.Stmt
	getByIdStmt    *sql.Stmt
	updateStmt     *sql.Stmt
	deleteStmt     *sql.Stmt
}

func NewPostgresUserRepository(db *sql.DB) (*PostgresUserRepository, error) {
	repo := &PostgresUserRepository{db: db}

	var err error

	// Подготовка всех запросов
	repo.createStmt, err = db.Prepare("INSERT INTO users (username, password, email) VALUES ($1, $2, $3) RETURNING id")
	if err != nil {
		return nil, err
	}

	repo.getByEmailStmt, err = db.Prepare("SELECT id, username, password, email FROM users WHERE email = $1")
	if err != nil {
		return nil, err
	}

	repo.getByIdStmt, err = db.Prepare("SELECT id, username, password, email FROM users WHERE id = $1")
	if err != nil {
		return nil, err
	}

	repo.updateStmt, err = db.Prepare("UPDATE users SET username = $1, password = $2, email = $3 WHERE id = $4")
	if err != nil {
		return nil, err
	}

	repo.deleteStmt, err = db.Prepare("DELETE FROM users WHERE id = $1")
	if err != nil {
		return nil, err
	}

	return repo, nil
}

// Close закрывает все подготовленные запросы
func (r *PostgresUserRepository) Close() error {
	var errs []error

	if r.createStmt != nil {
		if err := r.createStmt.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	if r.getByEmailStmt != nil {
		if err := r.getByEmailStmt.Close(); err != nil {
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

func (r *PostgresUserRepository) Create(username string, passwordHash string, email string) (*model.User, error) {

	var user model.User
	row := r.createStmt.QueryRow(username, passwordHash, email)
	err := row.Scan(&user.Id)
	if err != nil {
		return nil, err
	}
	user.Username = username
	user.PasswordHash = passwordHash
	user.Email = email
	return &user, nil
}

func (r *PostgresUserRepository) GetByEmail(email string) (*model.User, error) {
	row := r.getByEmailStmt.QueryRow(email)

	var user model.User
	err := row.Scan(&user.Id, &user.Username, &user.PasswordHash, &user.Email)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func (r *PostgresUserRepository) GetById(id uint) (*model.User, error) {
	row := r.getByIdStmt.QueryRow(id)
	var user model.User
	err := row.Scan(&user.Id, &user.Username, &user.PasswordHash, &user.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func (r *PostgresUserRepository) Update(user model.User) error {
	_, err := r.updateStmt.Exec(user.Username, user.PasswordHash, user.Email, user.Id)
	return err
}

func (r *PostgresUserRepository) Delete(id uint) error {
	_, err := r.deleteStmt.Exec(id)
	return err
}

func (r *PostgresUserRepository) List() ([]model.User, error) {
	rows, err := r.db.Query("SELECT id, username, password, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.Id, &u.Username, &u.PasswordHash, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
