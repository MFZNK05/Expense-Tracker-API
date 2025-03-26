package models

import (
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int    `json:"id" db:"id"`
	Name     string `json:"name" db:"name"`
	Email    string `json:"email" db:"email"`
	Password string `json:"-" db:"password"`
}

type LoginUser struct {
	Email    string `json:"email" db:"email"`
	Password string `json:"-" db:"password"`
}

type Expense struct {
	ID          int       `json:"id" db:"id"`
	UserID      int       `json:"user_id" db:"user_id"`
	Amount      float64   `json:"amount" db:"amount"`
	Description string    `json:"description,omitempty" db:"description"`
	Date        time.Time `json:"date,omitempty" db:"date"`
	CategoryID  int       `json:"category_id" db:"category_id"`
}

type Category struct {
	ID     int    `json:"id" db:"id"`
	Name   string `json:"name" db:"name"`
	UserID int    `json:"user_id" db:"user_id"`
}

type Storage interface {
	CreateExpense(*Expense) error
	GetExpenses() ([]*Expense, error)
	GetExpenseByID(int) (*Expense, error)
	GetExpensesbyCategory(string) ([]*Expense, error)
	UpdateExpense(*Expense) error
	DeleteExpense(int) error
	CreateCategory(*Category) error
	DeleteCategory(int) error
}

type Account interface {
	CreateUserAccount(*User) error
	LoginUserAccount(*LoginUser) (*User, error)
	GetUserDetails(int) (*User, error)
	DeleteUserDetails(int) error
}

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) (*PostgresStore, error) {
	return &PostgresStore{
		db: db,
	}, nil
}

func (s *PostgresStore) CreateExpense(e *Expense) error {

	query := `INSERT INTO expenses (
	user_id, amount, description, date, category_id
	)
	VALUES ($1, $2, $3, $4, $5) 
	RETURNING id`

	err := s.db.QueryRow(query, e.UserID, e.Amount, e.Description, e.Date, e.CategoryID).Scan(&e.ID)
	if err != nil {
		return err
	}
	return nil
}

func (s *PostgresStore) GetExpenses() ([]*Expense, error) {
	query := `SELECT id, user_id, amount, description, date, category_id FROM expenses`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var Expenses []*Expense

	for rows.Next() {
		var e Expense

		err := rows.Scan(&e.ID, &e.UserID, &e.Amount, &e.Description, &e.Date, &e.CategoryID)
		if err != nil {
			return nil, err
		}

		Expenses = append(Expenses, &e)
	}
	return Expenses, err
}

func (s *PostgresStore) GetExpenseByID(id int) (*Expense, error) {
	query := `SELECT id, user_id, amount, description, date, category_id FROM expenses WHERE id=$1`

	var e Expense

	err := s.db.QueryRow(query, id).Scan(&e.ID, &e.UserID, &e.Amount, &e.Description, &e.Date, &e.CategoryID)
	if err != nil {
		return nil, err
	}

	return &e, nil
}

func (s *PostgresStore) UpdateExpense(e *Expense) error {
	query := `UPDATE expenses SET user_id=$1, amount=$2, description=$3, date=$4, category_id=$5`

	_, err := s.db.Exec(query, e.UserID, e.Amount, e.Description, e.Date, e.CategoryID)
	return err
}

func (s *PostgresStore) DeleteExpense(id int) error {
	query := `DELETE FROM expenses WHERE id=$1`

	_, err := s.db.Exec(query, id)
	return err
}

func (s *PostgresStore) CreateUserAccount(u *User) error {
	hashedPassword, _ := hashPassword(u)

	query := `INSERT INTO users (name, email, password)
	VALUES ($1, $2, $3)
	RETURNING id`

	err := s.db.QueryRow(query, u.Name, u.Email, hashedPassword).Scan(&u.ID)
	if err != nil {
		return err
	}

	return nil
}

func (s *PostgresStore) LoginUserAccount(u *LoginUser) (*User, error) {
	var dbuser User

	query := `SELECT id, name, email, password FROM users WHERE email=$1`

	err := s.db.QueryRow(query, u.Email).Scan(&dbuser.ID, &dbuser.Name, &dbuser.Email, &dbuser.Password)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("Invalid email or password")
		}
		return nil, err
	}

	if !checkPassword(dbuser.Password, u.Password) {
		return nil, fmt.Errorf("Invalid email or password")
	}

	return &dbuser, nil
}

func hashPassword(u *User) ([]byte, error) {
	password, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	return password, nil
}

func checkPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

func (s *PostgresStore) GetUserDetails(id int) (*User, error) {
	var user User

	query := `SELECT id, name, email, password FROM users WHERE id=$1`

	err := s.db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email, &user.Password)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *PostgresStore) DeleteUserDetails(id int) error {
	query := `DELETE FROM users WHERE id=$1`

	_, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *PostgresStore) CreateCategory(c *Category) error {
	query := `INSERT INTO categories (name, user_id)
	VALUES ($1, $2)
	RETURNING id`

	err := s.db.QueryRow(query, c.Name, c.UserID).Scan(&c.ID)
	if err != nil {
		return err
	}

	return nil
}

func (s *PostgresStore) DeleteCategory(id int) error {
	query := `DELETE FROM categories WHERE id=$1`

	_, err := s.db.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *PostgresStore) GetExpensesbyCategory(name string) ([]*Expense, error) {
	var CategoryID int
	query1 := `SELECT id FROM categories WHERE name=$1`

	err := s.db.QueryRow(query1, name).Scan(&CategoryID)
	if err != nil {
		return nil, err
	}

	query2 := `SELECT id, user_id, amount, description, date, category_id FROM expenses WHERE id=$1`

	rows, err := s.db.Query(query2, CategoryID)

	defer rows.Close()

	var expenses []*Expense
	var expense Expense

	for rows.Next() {
		err := rows.Scan(&expense.ID, &expense.UserID, &expense.Amount, &expense.Description, &expense.Date, &expense.CategoryID)
		if err != nil {
			return nil, err
		}

		expenses = append(expenses, &expense)
	}

	return expenses, nil
}
