// Package main Notes API server.
//
// @title           Notes API
// @version         1.0
// @description     Учебный REST API для заметок (CRUD).
// @contact.name    Backend Course
// @contact.email   example@university.ru
// @BasePath        /api/v1

package main

import (
	"log"
	"net/http"

	"github.com/MatveySotnikov/notes-api/internal/core/service"
	httpx "github.com/MatveySotnikov/notes-api/internal/http"
	"github.com/MatveySotnikov/notes-api/internal/http/handlers"
	"github.com/MatveySotnikov/notes-api/internal/repo"

	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/MatveySotnikov/notes-api/docs"
)

func main() {
	noteRepo := repo.NewNoteRepoMem()
	noteService := service.NewNoteService(noteRepo)

	h := &handlers.Handler{
		Service: noteService,
	}

	r := httpx.NewRouter(h)

	// Swagger UI
	r.Get("/docs/*", httpSwagger.WrapHandler)

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
