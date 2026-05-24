package handler

import (
	"encoding/json"
	"html/template"
	"net/http"
	"strconv"

	"kanban/internal/repository"
)

type BoardHandler struct {
	boardRepo *repository.BoardRepository
	tmpls     map[string]*template.Template
}

func NewBoardHandler(boardRepo *repository.BoardRepository, tmpls map[string]*template.Template) *BoardHandler {
	return &BoardHandler{boardRepo: boardRepo, tmpls: tmpls}
}

func (h *BoardHandler) ListPage(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(UserIDKey).(int)

	boards, err := h.boardRepo.FindByUserID(r.Context(), userID)
	if err != nil {
		http.Error(w, "Failed to get boards", http.StatusInternalServerError)
		return
	}

	role, _ := r.Context().Value(RoleKey).(string)

	data := map[string]any{
		"Boards":   boards,
		"IsAdmin": role == "admin",
	}

	h.tmpls["boards"].ExecuteTemplate(w, "layout", data)
}

func (h *BoardHandler) Create(w http.ResponseWriter, r *http.Request) {
	UserID := r.Context().Value(UserIDKey).(int)
	r.ParseForm()
	name := r.Form.Get("name")
	description := r.Form.Get("description")

	board, err := h.boardRepo.CreateBoard(r.Context(), name, description, UserID)
	if err != nil {
		http.Error(w, "Failed to create board", http.StatusInternalServerError)
		return
	}
	h.tmpls["boards"].ExecuteTemplate(w, "board-item.html", board)
}

func (h *BoardHandler) DetailPage(w http.ResponseWriter, r *http.Request) {
    boardID, _ := strconv.Atoi(r.PathValue("id"))
    userID := r.Context().Value(UserIDKey).(int)

    members, _ := h.boardRepo.GetMembers(r.Context(), boardID)
    nonMembers, _ := h.boardRepo.GetNonMembers(r.Context(), boardID)

    currentRole := ""

    for _, m := range members {
        if m.UserID == userID {
            currentRole = m.Role
            break
        }
    }

    h.tmpls["board-detail"].ExecuteTemplate(w, "layout", map[string]any{
        "BoardID":        boardID,
        "Members":        members,
        "NonMembers":     nonMembers,
        "CurrentUserRole": currentRole,
    })
}

func (h *BoardHandler) GetMembers(w http.ResponseWriter, r *http.Request) {
	boardID, _ := strconv.Atoi(r.PathValue("id"))
	members, err := h.boardRepo.GetMembers(r.Context(), boardID)
	if err != nil {
		http.Error(w, "Failed to get members", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(members)
}

func (h *BoardHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	boardID, _ := strconv.Atoi(r.PathValue("id"))
 
	var body struct {
		Username string `json:"username"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Username == "" {
		http.Error(w, "Username tidak valid", http.StatusBadRequest)
		return
	}
 
	user, err := h.boardRepo.FindUserByUsername(r.Context(), body.Username)
	if err != nil {
		http.Error(w, "User tidak ditemukan", http.StatusNotFound)
		return
	}
 
	if err := h.boardRepo.AddMember(r.Context(), boardID, user.ID); err != nil {
		http.Error(w, "Gagal menambahkan member", http.StatusInternalServerError)
		return
	}
 
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (h *BoardHandler) RemoveMember(w http.ResponseWriter, r *http.Request) {
	boardID, _ := strconv.Atoi(r.PathValue("id"))
	userID, _ := strconv.Atoi(r.PathValue("userId"))

	err := h.boardRepo.RemoveMember(r.Context(), boardID, userID)
	if err != nil {
		http.Error(w, "Gagal menghapus member", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}