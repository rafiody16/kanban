package main

import (
	"html/template"
	"log"
	"net/http"
	"os"

	"kanban/config"
	"kanban/internal/handler"
	"kanban/internal/repository"
)

func main() {
	config.LoadEnv()

	db, err := config.NewDBPool()
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}
	defer db.Close()

	authTmpl := template.Must(template.ParseFiles(
		"web/templates/login.html",
		"web/templates/register.html",
	))

	appTmpls := make(map[string]*template.Template)

	loadAppTmpl := func(name string, files ...string) *template.Template {
		tmpl := template.Must(template.ParseFiles(files...))
		return template.Must(tmpl.ParseGlob("web/templates/fragments/*.html"))
	}

	appTmpls["boards"] = loadAppTmpl("boards", "web/templates/layout.html", "web/templates/boards.html")
	appTmpls["board-detail"] = loadAppTmpl("board-detail", "web/templates/layout.html", "web/templates/board-detail.html")
	appTmpls["logs"] = loadAppTmpl("logs", "web/templates/layout.html", "web/templates/logs.html")
	appTmpls["users"] = loadAppTmpl("users", "web/templates/layout.html", "web/templates/users.html")

	userRepo := repository.NewUserRepository(db)
	boardRepo := repository.NewBoardRepository(db)
	taskRepo := repository.NewTaskRepository(db)
	logRepo := repository.NewLogRepository(db) 

	authHandler := handler.NewAuthHandler(userRepo, authTmpl)
	boardHandler := handler.NewBoardHandler(boardRepo, appTmpls)
	taskHandler := handler.NewTaskHandler(taskRepo, appTmpls)
	logHandler := handler.NewLogHandler(logRepo, appTmpls) 
	adminUserHandler := handler.NewAdminUserHandler(userRepo, appTmpls)

	auth := handler.AuthMiddleware(userRepo)
	adminOnly := handler.AdminMiddleware(userRepo)

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// Auth
	mux.HandleFunc("GET /login", authHandler.LoginPage)
	mux.HandleFunc("POST /login", authHandler.Login)
	mux.HandleFunc("GET /register", authHandler.RegisterPage)
	mux.HandleFunc("POST /register", authHandler.Register)
	mux.HandleFunc("POST /logout", authHandler.Logout)
	mux.Handle("GET /admin/users", auth(adminOnly(http.HandlerFunc(adminUserHandler.ListPage))))
	mux.Handle("POST /admin/users/{id}/role", auth(adminOnly(http.HandlerFunc(adminUserHandler.UpdateRole))))
	mux.Handle("POST /admin/users/{id}", auth(adminOnly(http.HandlerFunc(adminUserHandler.Delete))))

	// Boards & Tasks
	mux.Handle("GET /boards", auth(http.HandlerFunc(boardHandler.ListPage)))
	mux.Handle("POST /boards", auth(http.HandlerFunc(boardHandler.Create)))
	mux.Handle("GET /boards/{id}", auth(http.HandlerFunc(boardHandler.DetailPage)))
	mux.Handle("GET /api/boards/{id}/members", auth(http.HandlerFunc(boardHandler.GetMembers)))
	mux.Handle("POST /api/boards/{id}/members", auth(http.HandlerFunc(boardHandler.AddMember)))
	mux.Handle("GET /boards/{id}/tasks", auth(http.HandlerFunc(taskHandler.List)))
	mux.Handle("POST /boards/{id}/tasks", auth(http.HandlerFunc(taskHandler.Create)))
	mux.Handle("PUT /tasks/{id}", auth(http.HandlerFunc(taskHandler.Update)))
	mux.Handle("DELETE /tasks/{id}", auth(http.HandlerFunc(taskHandler.Delete)))
	mux.Handle("DELETE /api/boards/{id}/members/{userId}", auth(http.HandlerFunc(boardHandler.RemoveMember)))


	mux.Handle("GET /logs/me", auth(http.HandlerFunc(logHandler.PersonalLogsPage)))
	mux.Handle("GET /admin/logs", auth(adminOnly(http.HandlerFunc(logHandler.SystemLogsPage))))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, "/login", http.StatusFound)
	})

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("Server running on port :" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}