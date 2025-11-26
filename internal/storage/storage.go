package storage

import (
	"encoding/json"
	"log"
	"os"
	"sync"

	"github.com/SoulStalker/link_checker/internal/models"
)

// Storage управляет хранением данных
type Storage struct {
	mu           sync.RWMutex
	batches      map[int]*models.CheckBatch
	currentID    int
	filename     string
	pendingTasks chan *models.CheckBatch // Канал для задач в обработке
}

// NewStorage создает новое хранилище
func NewStorage(filename string) *Storage {
	s := &Storage{
		batches:      make(map[int]*models.CheckBatch),
		filename:     filename,
		pendingTasks: make(chan *models.CheckBatch, 100), // Буфер для задач
	}
	s.load()
	return s
}

// Save сохраняет данные в файл
func (s *Storage) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := json.MarshalIndent(s.batches, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filename, data, 0644)
}

// load загружает данные из файла
func (s *Storage) load() {
	data, err := os.ReadFile(s.filename)
	if err != nil {
		if os.IsNotExist(err) {
			log.Println("Storage file not found, starting fresh")
			return
		}
		log.Printf("Error loading storage: %v\n", err)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := json.Unmarshal(data, &s.batches); err != nil {
		log.Printf("Error unmarshaling storage: %v\n", err)
		return
	}

	for id := range s.batches {
		if id > s.currentID {
			s.currentID = id
		}
	}

	log.Printf("Loaded %d batches from storage\n", len(s.batches))
}

// AddBatch добавляет новый набор проверок
func (s *Storage) AddBatch(batch *models.CheckBatch) {
	s.mu.Lock()
	s.currentID++
	batch.ID = s.currentID
	s.batches[batch.ID] = batch
	s.mu.Unlock()

	// Сохраняем асинхронно
	go s.Save()
}

// GetBatches возвращает наборы проверок по ID
func (s *Storage) GetBatches(ids []int) []*models.CheckBatch {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*models.CheckBatch, 0, len(ids))
	for _, id := range ids {
		if batch, ok := s.batches[id]; ok {
			result = append(result, batch)
		}
	}
	return result
}
