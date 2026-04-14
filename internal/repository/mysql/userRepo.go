package mysql

import (
	"belajar-clean-arsitektur/internal/domain"
	"database/sql"
	"errors"
)

type mysqlUserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) domain.UserRepository {
	return &mysqlUserRepo{db: db}
}

func (r *mysqlUserRepo) Save(u *domain.User) error {
	query := "INSERT INTO users (username, email) VALUES (?, ?)"
	_, err := r.db.Exec(query, u.Username, u.Email)
	return err
}
func (r *mysqlUserRepo) Delete(id int) error {
	query := "DELETE FROM users where id = ?"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}
	// Cek berapa baris yang terpengaruh
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errors.New("Nothing to remove")
	}
	return nil
}
func (r *mysqlUserRepo) FindByID(id int) (*domain.User, error) {
	u := &domain.User{}
	query := "SELECT id, username, email FROM users WHERE id = ?"
	err := r.db.QueryRow(query, id).Scan(&u.ID, &u.Username, &u.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return u, nil

}
func (r *mysqlUserRepo) Update(u *domain.User) error {
	query := "UPDATE users SET username = ?, email = ? WHERE id = ?"
	_, err := r.db.Exec(query, u.Username, u.Email, u.ID)
	return err
}

func (r *mysqlUserRepo) FindAll() ([]domain.User, error) {
	query := "SELECT id, username, email FROM users"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []domain.User
	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
func (r *mysqlUserRepo) DeleteAll() error {
	// truncate table
	_, err := r.db.Exec("TRUNCATE TABLE users")
	return err
}
