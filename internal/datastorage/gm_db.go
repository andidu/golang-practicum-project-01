package datastorage

import (
	"crypto/subtle"
	"database/sql"
	"errors"
	"time"

	"github.com/andidu/golang-practicum-project-01/internal/migrations"
	"github.com/andidu/golang-practicum-project-01/internal/model/accrualorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/localorder"
	"github.com/andidu/golang-practicum-project-01/internal/model/order"
	"github.com/andidu/golang-practicum-project-01/internal/model/points"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

type GMDB struct {
	db *sql.DB
	m  *migrate.Migrate
}

func NewDBStorage(dsn string) (GMDB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return GMDB{}, err
	}

	m, err := runDBMigrations(db)
	if err != nil {
		return GMDB{db, m}, err
	}

	return GMDB{db, m}, nil
}

func runDBMigrations(db *sql.DB) (*migrate.Migrate, error) {
	driver, err := pgx.WithInstance(db, &pgx.Config{})
	if err != nil {
		return nil, err
	}

	source, err := iofs.New(migrations.Files, ".")
	if err != nil {
		return nil, err
	}

	m, err := migrate.NewWithInstance(
		"iofs",
		source,
		"pgx5",
		driver,
	)
	if err != nil {
		return m, err
	}

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return m, err
	}
	return m, nil
}

const (
	GetUserByOrderQuery = "SELECT login FROM orders WHERE id = $1;"
)

func (db GMDB) VerifyPassword(login, password string) (bool, error) {
	row := db.db.QueryRow("SELECT password_hash, password_salt FROM users WHERE login = $1;", login)

	var passHash, passSalt []byte
	err := row.Scan(&passHash, &passSalt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, err
	}

	providedPassHash := getSecureHash(password, passSalt)
	return subtle.ConstantTimeCompare(passHash, providedPassHash) == 1, nil
}

func (db GMDB) DoesUserExist(login string) (bool, error) {
	row := db.db.QueryRow("SELECT EXISTS (SELECT 1 FROM users WHERE login = $1)", login)

	var exists bool
	err := row.Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (db GMDB) NewUser(login, password string) error {
	passHash, passSalt, err := generateSecureHash(password)
	if err != nil || passHash == nil || passSalt == nil {
		return errInternal
	}

	_, err = db.db.Exec("INSERT INTO users (login, password_hash, password_salt) VALUES ($1, $2, $3);", login, passHash, passSalt)
	if checkIfUniqueViolation(err, "users_pkey") {
		return ErrLoginTaken
	}
	return err
}

func (db GMDB) GetUserByOrder(orderID string) (string, bool, error) {
	row := db.db.QueryRow(GetUserByOrderQuery, orderID)
	return parseLogin(row)
}

func (db GMDB) NewOrder(orderID string, login string, timestamp time.Time) error {
	tr, err := db.db.Begin()
	if err != nil {
		return err
	}
	defer tr.Rollback()

	// ON CONFLICT (id) DO NOTHING is used to prevent transaction abort so that we can return the correct error
	res, err := tr.Exec("INSERT INTO orders (id, login, kind, status, timestamp) VALUES ($1, $2, 'accrual', 'NEW', $3) ON CONFLICT (id) DO NOTHING;", orderID, login, timestamp)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count <= 0 {
		row := tr.QueryRow(GetUserByOrderQuery, orderID)
		ordersLogin, ok, err := parseLogin(row)
		if err != nil {
			return err
		}
		if !ok {
			return ErrInvalidState
		}

		switch {
		case ordersLogin == login:
			return ErrOrderReupload
		case ordersLogin != "":
			return ErrOrderDuplication
		default:
			return ErrInvalidState
		}
	}

	err = tr.Commit()
	return err
}

func (db GMDB) GetOrdersByUser(login string) ([]localorder.LocalOrder, error) {
	rows, err := db.db.Query(`SELECT id, status, COALESCE(points, 0), timestamp FROM orders
		WHERE login = $1 AND kind = 'accrual' ORDER BY timestamp DESC, id ASC;`, login)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res = make([]localorder.LocalOrder, 0)

	for rows.Next() {
		var number string
		var status string
		var accrual float64
		var uploadedAt time.Time

		err := rows.Scan(&number, &status, &accrual, &uploadedAt)
		if err != nil {
			return nil, err
		}

		res = append(res, localorder.LocalOrder{
			Number:     number,
			Status:     status,
			Accrual:    accrual,
			UploadedAt: uploadedAt,
		})
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return res, nil
}

func (db GMDB) UpdateOrder(o accrualorder.AccrualOrder) error {
	tr, err := db.db.Begin()
	if err != nil {
		return err
	}
	defer tr.Rollback()

	newStatus, err := accrualorder.ConvertAccuralStatusToOrderstatus(o.Status)
	if err != nil {
		return err
	}

	row := tr.QueryRow("SELECT login, status FROM orders WHERE id = $1 AND kind = 'accrual' FOR UPDATE;", o.Number)

	var login, status string
	err = row.Scan(&login, &status)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrInvalidState
		}
		return err
	}

	if status == order.PROCESSED || status == order.INVALID {
		return nil
	}

	if newStatus == order.PROCESSED {
		_, err = tr.Exec("UPDATE users SET points_current = points_current + $2 WHERE login = $1;", login, o.Accrual)
		if err != nil {
			return err
		}
	}

	_, err = tr.Exec("UPDATE orders SET status = $2, points = $3 WHERE id = $1 AND kind = 'accrual';", o.Number, newStatus, o.Accrual)

	if err != nil {
		return err
	}

	err = tr.Commit()
	return err
}

func (db GMDB) GetBalance(login string) (points.Points, error) {
	row := db.db.QueryRow("SELECT points_current, points_withdrawn FROM users WHERE login = $1;", login)

	var current float64
	var withdrawn float64

	err := row.Scan(&current, &withdrawn)
	if err != nil {
		return points.Points{}, err
	}

	return points.Points{
		Current:   current,
		Withdrawn: withdrawn,
	}, nil
}

func (db GMDB) WithdrawPoints(login string, order string, price float64, timestamp time.Time) error {
	tr, err := db.db.Begin()
	if err != nil {
		return err
	}
	defer tr.Rollback()

	res, err := tr.Exec(`UPDATE users SET points_current = points_current - $2,
    	points_withdrawn = points_withdrawn + $2 WHERE login = $1 AND points_current >= $2;`, login, price)

	if err != nil {
		return err
	}
	b, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if b == 0 {
		return ErrNotEnoughPoints
	}

	_, err = tr.Exec("INSERT INTO orders (id, login, kind, points, timestamp) VALUES ($1, $2, 'withdrawal', $3, $4);", order, login, price, timestamp)

	if checkIfUniqueViolation(err, "orders_pkey") {
		return ErrOrderReupload
	}

	if err != nil {
		return err
	}

	err = tr.Commit()
	return err
}

func (db GMDB) GetWithdrawals(login string) ([]points.LocalWithdrawal, error) {
	rows, err := db.db.Query(`SELECT id, points, timestamp FROM orders 
		WHERE login = $1 AND kind = 'withdrawal' ORDER BY timestamp DESC, id ASC;`, login)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res = make([]points.LocalWithdrawal, 0)

	for rows.Next() {
		var order string
		var sum float64
		var processedAt time.Time

		err := rows.Scan(&order, &sum, &processedAt)
		if err != nil {
			return nil, err
		}

		res = append(res, points.LocalWithdrawal{
			Order:       order,
			Sum:         sum,
			ProcessedAt: processedAt,
		})
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return res, nil
}

func (db GMDB) GetUnprocessedOrders() ([]localorder.LocalOrder, error) {
	rows, err := db.db.Query(`SELECT id, status, COALESCE(points, 0), timestamp FROM orders
		WHERE kind = 'accrual' AND status IN ('NEW', 'PROCESSING') ORDER BY timestamp DESC, id ASC;`)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res = make([]localorder.LocalOrder, 0)

	for rows.Next() {
		var number string
		var status string
		var accrual float64
		var uploadedAt time.Time

		err := rows.Scan(&number, &status, &accrual, &uploadedAt)
		if err != nil {
			return nil, err
		}

		res = append(res, localorder.LocalOrder{
			Number:     number,
			Status:     status,
			Accrual:    accrual,
			UploadedAt: uploadedAt,
		})
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return res, nil
}

func (db GMDB) Close() {
	if db.db != nil {
		db.db.Close()
	}
	if db.m != nil {
		db.m.Close()
	}
}

// Helpers:

func parseLogin(row *sql.Row) (string, bool, error) {
	var login string
	err := row.Scan(&login)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}

	return login, true, nil
}

func checkIfUniqueViolation(err error, constraintName string) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		if pgErr.Code == pgerrcode.UniqueViolation && pgErr.ConstraintName == constraintName {
			return true
		}
	}
	return false
}
