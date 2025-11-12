package postgres

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type Config struct {
	Host     string `yaml:"host" env:"POSTGRES_HOST" env-default:"localhost"`
	Port     uint16 `yaml:"port" env:"POSTGRES_PORT" env-default:"5432"`
	Username string `yaml:"username" env:"USERNAME" env-default:"root"`
	Password string `yaml:"password" env:"PASSWORD" env-default:"qwerty"`
	Database string `yaml:"database" env:"DATABASE" env-default:"postgres"`

	MinConns int32 `yaml:"min_conns" env:"MIN_CONNS" env-default:"5"`
	MaxConns int32 `yaml:"max_conns" env:"MAX_CONNS" env-default:"10"`
}

func New(ctx context.Context, config Config) (*pgxpool.Pool, error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		config.Username,
		config.Password,
		config.Host,
		config.Port,
		config.Database)

	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("unable to parse pool config: %w", err)
	}
	poolConfig.MinConns = config.MinConns
	poolConfig.MaxConns = config.MaxConns

	conn, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to connect to database: %w", err)
	}

	return conn, nil
}

type Customer struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	Email     string    `json:"email"`
	Notes     string    `json:"notes"`
	CreatedAt time.Time `json:"created_at"`
}

func InsertCustomer(ctx context.Context, db *pgxpool.Pool, name, phone, email, notes string) (*Customer, error) {
	var customer Customer
	query := `
		INSERT INTO customers (name, phone, email, notes)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, phone, email, notes, created_at`
	err := db.QueryRow(ctx, query, name, phone, email, notes).Scan(&customer.ID, &customer.Name, &customer.Phone, &customer.Email, &customer.Notes, &customer.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("error inserting customer: %w", err)
	}
	return &customer, nil
}

func GetCustomerByColumn(ctx context.Context, db *pgxpool.Pool, column string, value interface{}) ([]Customer, error) {
	validColumns := map[string]bool{
		"id":         true,
		"name":       true,
		"phone":      true,
		"email":      true,
		"notes":      true,
		"created_at": true,
	}

	if !validColumns[column] {
		return nil, fmt.Errorf("invalid column name: %s", column)
	}

	query := fmt.Sprintf("SELECT id, name, phone, email, notes, created_at FROM customers WHERE %s = $1", column)

	rows, err := db.Query(ctx, query, value)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve persons: %w", err)
	}
	defer rows.Close()

	var customers []Customer
	for rows.Next() {
		var c Customer
		err := rows.Scan(&c.ID, &c.Name, &c.Phone, &c.Email, &c.Notes, &c.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("error retrieving customer: %w", err)
		}
		customers = append(customers, c)
	}

	return customers, nil
}

func DeleteCustomer(ctx context.Context, db *pgxpool.Pool, id int) error {
	query := "DELETE FROM customers WHERE id = $1"
	_, err := db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("error deleting customer: %w", err)
	}
	return nil
}

func ChangeCustomerParams(ctx context.Context, db *pgxpool.Pool, id int, name, phone, email, notes string) (*Customer, error) {
	query := `
		UPDATE customers
		SET name = $1, phone = $2, email = $3, notes = $4
		WHERE id = $5
		RETURNING id, name, phone, email, notes, created_at`
	var customer Customer
	err := db.QueryRow(ctx, query, name, phone, email, notes, id).Scan(&customer.ID, &customer.Name, &customer.Phone, &customer.Email, &customer.Notes, &customer.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("error updating customer: %w", err)
	}
	return &customer, nil
}

type User struct {
	ID        int       `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	Role      string    `json:"role"`
	ApiKey    string    `json:"api_key"`
	CreatedAt time.Time `json:"created_at"`
}

func GetUserByAPIKey(ctx context.Context, db *pgxpool.Pool, apiKey string) (*User, error) {
	query := fmt.Sprintf("SELECT id, email, password, role FROM users WHERE api_key = $1", apiKey)
	var user User
	err := db.QueryRow(ctx, query, apiKey).Scan(&user.ID, &user.Email, &user.Password, &user.Role)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, fmt.Errorf("no user found with API key: %s", apiKey)
		}
		return nil, fmt.Errorf("error retrieving user by API key: %w", err)
	}
	return &user, nil
}
