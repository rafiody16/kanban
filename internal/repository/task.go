package repository

import (
	"fmt"
	"context"
	"kanban/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepository struct {
	db *pgxpool.Pool
}

func NewTaskRepository(db *pgxpool.Pool) *TaskRepository {
	return &TaskRepository{db: db}
}

func (r *TaskRepository) CreateTask(ctx context.Context, task *model.Task) (*model.Task, error) {
	err := r.db.QueryRow(ctx,
		`INSERT INTO tasks (board_id, title, description, status, priority, assigned_to, due_date, created_by)
		 VALUES ($1, $2, $3, $4, $5, NULLIF($6::int, 0), NULLIF($7::timestamp, '0001-01-01'::timestamp), $8)
		 RETURNING id, created_at, updated_at`,
		task.BoardID, task.Title, task.Description, task.Status, task.Priority, task.AssignedTo, task.DueDate, task.CreatedBy,
	).Scan(&task.ID, &task.CreatedAt, &task.UpdatedAt)
	return task, err
}

func (r *TaskRepository) FindByBoard(ctx context.Context, BoardID int) ([]model.Task, error) {
	rows, err := r.db.Query(ctx,
		`SELECT t.id, t.board_id, t.title, COALESCE(t.description, ''), t.status, t.priority, t.created_by, COALESCE(t.assigned_to, 0), COALESCE(t.due_date, '0001-01-01'::timestamp), t.created_at, t.updated_at,
                COALESCE(u.id, 0), COALESCE(u.username, ''), COALESCE(u.fullname, '')
         FROM tasks t
         LEFT JOIN users u ON t.assigned_to = u.id
         WHERE t.board_id = $1 AND t.deleted_at IS NULL 
         ORDER BY 
            CASE t.priority
                WHEN 'high' THEN 1
                WHEN 'normal' THEN 2
                WHEN 'low' THEN 3
                ELSE 4
            END`,
		BoardID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []model.Task
	for rows.Next() {
		var task model.Task
		var assignedUser model.User
		
		err := rows.Scan(
			&task.ID, &task.BoardID, &task.Title, &task.Description, &task.Status, &task.Priority, &task.CreatedBy, &task.AssignedTo, &task.DueDate, &task.CreatedAt, &task.UpdatedAt,
			&assignedUser.ID, &assignedUser.Username, &assignedUser.Fullname,
		)
		
		if err != nil {
			fmt.Println("Error scan task:", err)
			continue
		}

		if assignedUser.ID != 0 {
			// task.AssignedUser = &assignedUser 
		}

		tasks = append(tasks, task)
	}
	return tasks, nil
}

func (r *TaskRepository) GetTaskByID(ctx context.Context, taskID int) (*model.Task, error) {
	var task model.Task
	err := r.db.QueryRow(ctx,
		`SELECT id, board_id, title, COALESCE(description, ''), status, priority, created_by, COALESCE(assigned_to, 0), COALESCE(due_date, '0001-01-01') 
         FROM tasks 
         WHERE id = $1 AND deleted_at IS NULL`,
		taskID,
	).Scan(
		&task.ID, &task.BoardID, &task.Title, &task.Description,
		&task.Status, &task.Priority, &task.CreatedBy, &task.AssignedTo, &task.DueDate,
	)
	return &task, err
}

func (r *TaskRepository) UpdateTask(ctx context.Context, task *model.Task) error {
	_, err := r.db.Exec(ctx,
		`UPDATE tasks SET 
            title = $1, 
            description = $2, 
            status = $3, 
            priority = $4, 
            assigned_to = NULLIF($5::int, 0), 
            due_date = NULLIF($6::timestamp, '0001-01-01'::timestamp), 
            updated_at = NOW()
		 WHERE id = $7 AND deleted_at IS NULL`,
		task.Title, task.Description, task.Status, task.Priority, task.AssignedTo, task.DueDate, task.ID,
	)
	return err
}

func (r *TaskRepository) DeleteTask(ctx context.Context, TaskID int) error {
	_, err := r.db.Exec(ctx,
		`UPDATE tasks SET deleted_at = NOW() WHERE id = $1`,
		 TaskID,
	)
	return err
}

func (r *TaskRepository) LogAction(ctx context.Context, TaskID, UserID int, Action, Note string) error {
	_, err := r.db.Exec(ctx,
		`INSERT INTO task_logs (task_id, user_id, action, note)
		 VALUES ($1, $2, $3, $4)`,
		 TaskID, UserID, Action, Note,
	)
	return err
}