package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/lucianoZgabriel/task-manager-api/handlers"
	"github.com/lucianoZgabriel/task-manager-api/models"
)

// welcomeHandler deve responder com JSON de boas-vindas para a API
func welcomeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"message": "Bem-vindo à Task Manager API! 🚀", "version": "1.0.0"}`)
}

func main() {
	// Inicializar storage
	storage := models.NewTaskStorage()

	// Inicializar handlers
	taskHandler := handlers.NewTaskHandler(storage)

	// Configurar rotas com versionamento da API
	http.HandleFunc("/", welcomeHandler)
	http.HandleFunc("/api/v1/tasks", taskHandler.GetTasks)

	// Configurar servidor
	port := ":8080"
	fmt.Printf("🚀 Task Manager API iniciando na porta %s\n", port)
	fmt.Println("📝 Endpoints disponíveis:")
	fmt.Println("   GET / - Welcome message")
	fmt.Println("   GET /api/v1/tasks - List tasks")

	// Iniciar servidor
	log.Fatal(http.ListenAndServe(port, nil))
}
