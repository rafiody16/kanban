package handler

import (
	"net/http"
	"crypto/rand"
	"encoding/hex"
	"html/template"
	"log"

	"kanban/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthHandler struct {
    userRepo *repository.UserRepository
    tmpl     *template.Template
}

func NewAuthHandler(userRepo *repository.UserRepository, tmpl *template.Template) *AuthHandler {
    return &AuthHandler{userRepo: userRepo, tmpl: tmpl}
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
    h.tmpl.ExecuteTemplate(w, "login.html", nil)
}

func (h *AuthHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
    err := h.tmpl.ExecuteTemplate(w, "register.html", nil)
    if err != nil {
        log.Println("Template error:", err)
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
    r.ParseForm()
    username := r.FormValue("username")
    password := r.FormValue("password")

    log.Println("Login attempt:", username)

    user, err := h.userRepo.FindByUsername(r.Context(), username)
    if err != nil {
        log.Println("FindByUsername error:", err)
        h.tmpl.ExecuteTemplate(w, "login.html", map[string]any{"Error": "Username atau password salah"})
        return
    }

    log.Println("User found, checking password...")
    log.Println("Stored hash:", user.Password)

    if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
        log.Println("Password mismatch:", err)
        h.tmpl.ExecuteTemplate(w, "login.html", map[string]any{"Error": "Username atau password salah"})
        return
    }

    log.Println("Login success, creating session...")
    b := make([]byte, 32)
    rand.Read(b)
    sessionID := hex.EncodeToString(b)
    h.userRepo.CreateSession(r.Context(), sessionID, user.ID)

    http.SetCookie(w, &http.Cookie{Name: "session_id", Value: sessionID, HttpOnly: true, Path: "/"})
    http.Redirect(w, r, "/boards", http.StatusFound)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
    r.ParseForm()
    username := r.FormValue("username")
    password := r.FormValue("password")
    fullName := r.FormValue("full_name")

    hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    _, err := h.userRepo.CreateUser(r.Context(), username, string(hash), fullName)
    if err != nil {
        h.tmpl.ExecuteTemplate(w, "register.html", map[string]any{"Error": "Username sudah digunakan"})
        return
    }
    http.Redirect(w, r, "/login", http.StatusFound)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		h.userRepo.DeleteSession(r.Context(), cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}