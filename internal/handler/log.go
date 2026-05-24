package handler

import (
	"html/template"
	"net/http"

	"kanban/internal/repository"
)

type LogHandler struct {
	logRepo *repository.LogRepository
	tmpls    map[string]*template.Template
}

func NewLogHandler(logRepo *repository.LogRepository, tmpls map[string]*template.Template) *LogHandler {
    return &LogHandler{logRepo: logRepo, tmpls: tmpls}
}

func (h *LogHandler) PersonalLogsPage(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int)

	logs, err := h.logRepo.GetPersonalLogs(r.Context(), userID)
	if err != nil {
		http.Error(w, "Gagal mengambil log pribadi", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Title":       "Log Aktivitas Saya",
		"IsAdminView": false,
		"Logs":        logs,
	}

	err = h.tmpls["logs"].ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
	}
}

func (h *LogHandler) SystemLogsPage(w http.ResponseWriter, r *http.Request) {
	logs, err := h.logRepo.GetAllSystemLogs(r.Context())
	if err != nil {
		http.Error(w, "Gagal mengambil log sistem", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Title":       "Log Sistem Keseluruhan (Admin)",
		"IsAdminView": true, 
		"Logs":        logs,
	}

	err = h.tmpls["logs"].ExecuteTemplate(w, "layout", data)
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
	}
}