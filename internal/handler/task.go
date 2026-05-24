package handler

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"
	"time"

	"kanban/internal/model"
	"kanban/internal/repository"
)

type TaskHandler struct {
	taskRepo *repository.TaskRepository
	tmpls    map[string]*template.Template
}

func NewTaskHandler(taskRepo *repository.TaskRepository, tmpls map[string]*template.Template) *TaskHandler {
	return &TaskHandler{taskRepo: taskRepo, tmpls: tmpls}
}

func (h *TaskHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	boardID, _ := strconv.Atoi(r.PathValue("id"))
	tasks, err := h.taskRepo.FindByBoard(r.Context(), boardID)
	if err != nil {
		http.Error(w, "Failed to get tasks", http.StatusInternalServerError)
		return
	}

	grouped := map[string][]model.Task{
		"todo":        {},
		"in_progress": {},
		"done":        {},
	}
	for _, t := range tasks {
		grouped[t.Status] = append(grouped[t.Status], t)
	}

	err = h.tmpls["board-detail"].ExecuteTemplate(w, "task-columns", map[string]any{
		"BoardID": boardID,
		"Grouped": grouped,
	})

	if err != nil {
		http.Error(w, "Failed to render tasks", http.StatusInternalServerError)
	}
}

func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
	boardID, _ := strconv.Atoi(r.PathValue("id"))
	UserID := r.Context().Value(UserIDKey).(int)
	r.ParseForm()

	var dueDate *time.Time 
	dueDateStr := r.Form.Get("due_date")
	if dueDateStr != "" {
		parsedDate, err := time.Parse("2006-01-02", dueDateStr)
		if err == nil {
			dueDate = &parsedDate
		}
	}

	task := &model.Task{
		BoardID:     boardID,
		Title:       r.Form.Get("title"),
		Description: r.Form.Get("description"),
		Status:      r.Form.Get("status"),
		Priority:    r.Form.Get("priority"),
		DueDate:     dueDate, 
		CreatedBy:   UserID,
	}

	created, err := h.taskRepo.CreateTask(r.Context(), task)
	if err != nil {
		http.Error(w, "Failed to create task", http.StatusInternalServerError)
		return
	}

	h.taskRepo.LogAction(r.Context(), created.ID, UserID, "created", "Task Created")
	err = h.tmpls["board-detail"].ExecuteTemplate(w, "task-card", created)
	if err != nil {
		http.Error(w, "Failed to render task", http.StatusInternalServerError)
	}
}

func (h *TaskHandler) Update(w http.ResponseWriter, r *http.Request) {
	taskID, _ := strconv.Atoi(r.PathValue("id"))
	UserID := r.Context().Value(UserIDKey).(int)

	existingTask, err := h.taskRepo.GetTaskByID(r.Context(), taskID)
	if err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	var reqBody model.Task
	json.NewDecoder(r.Body).Decode(&reqBody)

	if reqBody.Title != "" {
		existingTask.Title = reqBody.Title
	}
	if reqBody.Description != "" {
		existingTask.Description = reqBody.Description
	}
	if reqBody.Status != "" {
		existingTask.Status = reqBody.Status
	}
	if reqBody.Priority != "" {
		existingTask.Priority = reqBody.Priority
	}

	if err := h.taskRepo.UpdateTask(r.Context(), existingTask); err != nil {
		http.Error(w, "Failed to update task", http.StatusInternalServerError)
		return
	}

	h.taskRepo.LogAction(r.Context(), existingTask.ID, UserID, "updated", "Task Updated")
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(existingTask)
}

func (h *TaskHandler) Delete(w http.ResponseWriter, r *http.Request) {
	taskID, _ := strconv.Atoi(r.PathValue("id"))
	UserID := r.Context().Value(UserIDKey).(int)

	h.taskRepo.LogAction(r.Context(), taskID, UserID, "deleted", "Task Deleted")
	h.taskRepo.DeleteTask(r.Context(), taskID)
	w.WriteHeader(http.StatusOK)
}