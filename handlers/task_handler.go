package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/lucianoZgabriel/task-manager-api/models"
)

// TaskHandler gerencia as requisições relacionadas às tasks
type TaskHandler struct {
	storage *models.TaskStorage
}

// NewTaskHandler cria uma nova instância do handler
func NewTaskHandler(storage *models.TaskStorage) *TaskHandler {
	return &TaskHandler{storage: storage}
}

// APIResponse representa a estrutura padrão de resposta da API
type APIResponse struct {
	Data      interface{} `json:"data"`
	Message   string      `json:"message"`
	Status    string      `json:"status"`
	Timestamp string      `json:"timestamp"`
}

// GetTasks responde com a lista de todas as tasks
func (th *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	//TODO: por enquanto retornamos uma lista vazia
	//Busca real será implementada no próximo sprint

	response := APIResponse{
		Data:      []models.Task{},
		Message:   "Tasks retrieved successfully",
		Status:    "success",
		Timestamp: time.Now().Format(time.RFC3339),
	}

	json.NewEncoder(w).Encode(response)
}
