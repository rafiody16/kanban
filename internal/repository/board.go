package repository

import (
	"context"
	"kanban/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BoardRepository struct {
	db *pgxpool.Pool
}

func NewBoardRepository(db *pgxpool.Pool) *BoardRepository {
	return &BoardRepository{db: db}
}

func (r *BoardRepository) CreateBoard(ctx context.Context, Name, Description string, UserID int) (*model.Board, error) {
	board := &model.Board{}
	tx, _ := r.db.Begin(ctx)
	defer tx.Rollback(ctx)
	
	err := r.db.QueryRow(ctx, 
		`INSERT INTO boards (name, description, created_by)
		 VALUES ($1, $2, $3) 
		 RETURNING id, name, description, created_by, created_at`,
		 Name, Description, UserID,
	).Scan(&board.ID, &board.Name, &board.Description, &board.CreatedBy, &board.CreatedAt)
	if err != nil {
		return nil, err
	}

	_, err = r.db.Exec(ctx, 
		`INSERT INTO board_members (board_id, user_id, role)
		 VALUES ($1, $2, 'owner')`,
		 board.ID, UserID,
	)

	if err != nil {
		return nil, err
	}
	tx.Commit(ctx)
	return board, nil
}

func (r *BoardRepository) FindByUserID(ctx context.Context, UserID int) ([]model.Board, error) {
	rows, err := r.db.Query(ctx,
		`SELECT b.id, b.name, b.description, b.created_by, b.created_at
		 FROM boards b
		 JOIN board_members bm ON b.id = bm.board_id
		 WHERE bm.user_id = $1 AND b.deleted_at IS NULL`,
		 UserID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var boards []model.Board
	for rows.Next() {
		var board model.Board
		rows.Scan(&board.ID, &board.Name, &board.Description, &board.CreatedBy, &board.CreatedAt)
		boards = append(boards, board)
	}
	return boards, nil
}

func (r *BoardRepository) FindUserByUsername(ctx context.Context, username string) (*model.User, error) {
	user := &model.User{}
	err := r.db.QueryRow(ctx,
		`SELECT id, username, fullname FROM users WHERE username = $1 AND deleted_at IS NULL`,
		username,
	).Scan(&user.ID, &user.Username, &user.Fullname)
	return user, err
}

func (r *BoardRepository) GetMembers(ctx context.Context, BoardID int) ([]model.BoardMember, error) {
	rows, err := r.db.Query(ctx,
		`SELECT bm.id, bm.board_id, bm.user_id, bm.role, bm.joined_at,
                u.username, u.fullname
         FROM board_members bm
         JOIN users u ON u.id = bm.user_id
         WHERE bm.board_id = $1`,
		 BoardID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []model.BoardMember
	for rows.Next() {
		var member model.BoardMember
		rows.Scan(&member.ID, &member.BoardID, &member.UserID, &member.Role, &member.JoinedAt,
			&member.User.Username, &member.User.Fullname)
		members = append(members, member)
	}
	return members, nil
}

func (r *BoardRepository) AddMember(ctx context.Context, BoardID, UserID int) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO board_members (board_id, user_id, role)
		 VALUES ($1, $2, 'member')
		 ON CONFLICT (board_id, user_id) DO NOTHING`,
		 BoardID, UserID,
	)
	return err
}

func (r *BoardRepository) GetNonMembers(ctx context.Context, BoardID int) ([]model.User, error) {
    rows, err := r.db.Query(ctx,
        `SELECT id, username, fullname FROM users
         WHERE deleted_at IS NULL
         AND id NOT IN (
             SELECT user_id FROM board_members WHERE board_id = $1
         )`,
        BoardID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []model.User
    for rows.Next() {
        var u model.User
        rows.Scan(&u.ID, &u.Username, &u.Fullname)
        users = append(users, u)
    }
    return users, nil
}

func (r *BoardRepository) RemoveMember(ctx context.Context, BoardID, UserID int) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM board_members
		 WHERE board_id = $1
		 AND user_id = $2
		 AND role != 'owner'`,
		BoardID, UserID,
	)
	return err
}

func (r *BoardRepository) DeleteBoard(ctx context.Context, BoardID int) error {
	_, err := r.db.Exec(ctx,
		`UPDATE boards SET deleted_at = NOW() WHERE id = $1`,
		 BoardID,
	)
	return err
}