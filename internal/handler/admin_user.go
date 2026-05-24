package handler

import (
	"html/template"
	"net/http"
	"strconv"

	"kanban/internal/repository"
)

type AdminUserHandler struct {
	userRepo *repository.UserRepository
	tmpls    map[string]*template.Template
}

func NewAdminUserHandler(
	userRepo *repository.UserRepository,
	tmpls map[string]*template.Template,
) *AdminUserHandler {
	return &AdminUserHandler{
		userRepo: userRepo,
		tmpls:    tmpls,
	}
}

func (h *AdminUserHandler) ListPage(w http.ResponseWriter, r *http.Request) {
	users, err := h.userRepo.FindAll(r.Context())
	if err != nil {
		http.Error(w, "Failed get users", http.StatusInternalServerError)
		return
	}

	role, _ := r.Context().Value(RoleKey).(string)

	data := map[string]any{
		"Users":    users,
		"IsAdmin": role == "admin",
	}

	h.tmpls["users"].ExecuteTemplate(w, "layout", data)
}

func (h *AdminUserHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, _ := strconv.Atoi(idStr)

	role := r.FormValue("role")

	err := h.userRepo.UpdateRole(r.Context(), id, role)
	if err != nil {
		http.Error(w, "Failed update role", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}

func (h *AdminUserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, _ := strconv.Atoi(idStr)

	err := h.userRepo.DeleteUser(r.Context(), id)
	if err != nil {
		http.Error(w, "Failed delete user", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/admin/users", http.StatusSeeOther)
}