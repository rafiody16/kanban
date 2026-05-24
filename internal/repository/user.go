package repository

import (
	"context"
	"kanban/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindAll(ctx context.Context) ([]model.User, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, username, fullname, role, created_at
		 FROM users
		 WHERE deleted_at IS NULL
		 ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User

	for rows.Next() {
		var user model.User

		err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Fullname,
			&user.Role,
			&user.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	return users, nil
}

func (r *UserRepository) UpdateRole(ctx context.Context, id int, role string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users
		 SET role = $1
		 WHERE id = $2`,
		role, id,
	)

	return err
}

func (r *UserRepository) DeleteUser(ctx context.Context, id int) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users
		 SET deleted_at = NOW()
		 WHERE id = $1`,
		id,
	)

	return err
}

func (r *UserRepository) CreateUser(ctx context.Context, Username, Password, Fullname string) (*model.User, error) {
	user := &model.User{}
	err := r.db.QueryRow(ctx, 
		`INSERT INTO users (username, password, fullname)
		 VALUES ($1, $2, $3) 
		 RETURNING id, username, password, fullname, created_at`,
		 Username, Password, Fullname, 
	).Scan(&user.ID, &user.Username, &user.Password, &user.Fullname, &user.CreatedAt)
	return user, err
}

func (r *UserRepository) FindByUsername(ctx context.Context, Username string) (*model.User, error) {
	user := &model.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, username, password, fullname, created_at
		 FROM users WHERE username = $1 AND deleted_at IS NULL`,
		 Username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Fullname, &user.CreatedAt)
	return user, err
}

func (r *UserRepository) CreateSession(ctx context.Context, sessionID string, userId int) error {
	_, err := r.db.Exec(ctx, 
		`INSERT INTO sessions (id, user_id, expires_at)
		 VALUES ($1, $2, NOW() + INTERVAL '24 hours')`,
		 sessionID, userId,
	)
	return err
}

func (r *UserRepository) FindByID(ctx context.Context, id int) (*model.User, error) {
    var user model.User
    err := r.db.QueryRow(ctx, "SELECT id, username, fullname, role FROM users WHERE id = $1", id).
        Scan(&user.ID, &user.Username, &user.Fullname, &user.Role)
    return &user, err
}

func (r *UserRepository) FindSession(ctx context.Context, sessionID string) (*model.Session, error) {
    session := &model.Session{}
    err := r.db.QueryRow(ctx,
        `SELECT id, user_id, expires_at
         FROM sessions WHERE id = $1 AND expires_at > NOW()`,
        sessionID,
    ).Scan(&session.ID, &session.UserID, &session.ExpiresAt)
    return session, err
}

func (r *UserRepository) DeleteSession(ctx context.Context, sessionID string) error {
	_, err := r.db.Exec(ctx, 
		`DELETE FROM sessions WHERE id = $1`,
		 sessionID,
	)
	return err
}