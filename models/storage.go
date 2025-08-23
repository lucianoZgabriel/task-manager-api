package models

import (
	"sync"
	"time"
)

// TaskStorage gerencia as tasks em memória
type TaskStorage struct {
	tasks  map[int]*Task
	nextID int
	mutex  sync.RWMutex
}

// NewTaskStorage cria uma nova instância do storage
func NewTaskStorage() *TaskStorage {
	storage := &TaskStorage{
		tasks:  make(map[int]*Task),
		nextID: 1,
	}

	// Adicionar dados de exemplo
	storage.seedData()
	return storage
}

// seedData adiciona tasks de exemplo
func (ts *TaskStorage) seedData() {
	now := time.Now()

	sampleTasks := []*Task{
		{
			ID:          1,
			Title:       "Implementar API REST",
			Description: "Desenvolver endpoints para gerenciamento de tasks",
			Status:      StatusInProgress,
			Priority:    PriorityHigh,
			CreatedAt:   now.Add(-2 * 24 * time.Hour),
			UpdatedAt:   now.Add(-1 * time.Hour),
		},
		{
			ID:          2,
			Title:       "Escrever testes unitários",
			Description: "Criar testes para todos os handlers",
			Status:      StatusPending,
			Priority:    PriorityMedium,
			CreatedAt:   now.Add(-1 * 24 * time.Hour),
			UpdatedAt:   now.Add(-1 * 24 * time.Hour),
		},
		{
			ID:          3,
			Title:       "Deploy da aplicação",
			Description: "",
			Status:      StatusPending,
			Priority:    PriorityLow,
			CreatedAt:   now.Add(-6 * time.Hour),
			UpdatedAt:   now.Add(-6 * time.Hour),
		},
	}

	for _, task := range sampleTasks {
		ts.tasks[task.ID] = task
	}
	ts.nextID = 4
}
