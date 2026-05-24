package repository

import (
	"context"
	"kanban/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type LogRepository struct {
	db *pgxpool.Pool
}

func NewLogRepository(db *pgxpool.Pool) *LogRepository {
	return &LogRepository{db: db}
}

func (r *LogRepository) GetPersonalLogs(ctx context.Context, userID int) ([]model.TaskLog, error) {
	rows, err := r.db.Query(ctx,
		`SELECT tl.id, tl.task_id, t.title, tl.action, tl.note, tl.timestamp 
		 FROM task_logs tl
		 JOIN tasks t ON tl.task_id = t.id
		 WHERE tl.user_id = $1
		 ORDER BY tl.timestamp DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []model.TaskLog
	for rows.Next() {
		var log model.TaskLog
		err := rows.Scan(&log.ID, &log.TaskID, &log.TaskTitle, &log.Action, &log.Note, &log.Timestamp)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}
	return logs, nil
}

func (r *LogRepository) GetAllSystemLogs(ctx context.Context) ([]model.TaskLog, error) {
	rows, err := r.db.Query(ctx,
		`SELECT tl.id, tl.task_id, t.title, tl.user_id, u.fullname, tl.action, tl.note, tl.timestamp 
		 FROM task_logs tl
		 JOIN tasks t ON tl.task_id = t.id
		 JOIN users u ON tl.user_id = u.id
		 ORDER BY tl.timestamp DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []model.TaskLog
	for rows.Next() {
		var log model.TaskLog
		err := rows.Scan(&log.ID, &log.TaskID, &log.TaskTitle, &log.UserID, &log.UserFullname, &log.Action, &log.Note, &log.Timestamp)
		if err != nil {
			continue
		}
		logs = append(logs, log)
	}
	return logs, nil
}