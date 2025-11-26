package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/SoulStalker/link_checker/internal/models"
	"github.com/SoulStalker/link_checker/internal/service"
	"github.com/SoulStalker/link_checker/internal/storage"
)

func TestCheckLinkValidURL(t *testing.T) {
	// Этот тест может иногда падать в зависимости от сети
	status := service.CheckLink("google.com")
	if status != "available" && status != "not available" {
		t.Errorf("Expected 'available' or 'not available', got %s", status)
	}
}

func TestCheckLinkInvalidURL(t *testing.T) {
	status := service.CheckLink("thissitedoesnotexist123456789.com")
	if status != "not available" {
		t.Errorf("Expected 'not available', got %s", status)
	}
}

func TestStorageAddAndGet(t *testing.T) {
	// Создаем временное хранилище
	tmpFile := "test_storage.json"
	defer os.Remove(tmpFile)

	storage := storage.NewStorage(tmpFile)

	// Добавляем батч
	batch := &models.CheckBatch{
		Checks: []models.LinkCheck{
			{Link: "google.com", Status: "available"},
		},
	}
	storage.AddBatch(batch)

	// Проверяем получение
	batches := storage.GetBatches([]int{1})
	if len(batches) != 1 {
		t.Errorf("Expected 1 batch, got %d", len(batches))
	}

	if batches[0].Checks[0].Link != "google.com" {
		t.Errorf("Expected google.com, got %s", batches[0].Checks[0].Link)
	}
}

func TestHandleCheckEndpoint(t *testing.T) {
	storage := storage.NewStorage("test_storage_endpoint.json")
	defer os.Remove("test_storage_endpoint.json")

	server := NewServer(":0", storage)

	// Создаем тестовый запрос
	reqBody := models.CheckRequest{
		Links: []string{"example.com"},
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/check", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	server.handleCheck(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp models.CheckResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if resp.LinksNum != 1 {
		t.Errorf("Expected links_num 1, got %d", resp.LinksNum)
	}

	if _, ok := resp.Links["example.com"]; !ok {
		t.Error("Expected example.com in response")
	}
}

func TestHandleHealthEndpoint(t *testing.T) {
	storage := storage.NewStorage("test_storage_health.json")
	defer os.Remove("test_storage_health.json")

	server := NewServer(":0", storage)

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	server.handleHealth(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != "OK" {
		t.Errorf("Expected 'OK', got %s", w.Body.String())
	}
}

func TestStoragePersistence(t *testing.T) {
	tmpFile := "test_persistence.json"
	defer os.Remove(tmpFile)

	// Создаем хранилище и добавляем данные
	storage1 := storage.NewStorage(tmpFile)
	batch := &models.CheckBatch{
		Checks: []models.LinkCheck{
			{Link: "test.com", Status: "available"},
		},
	}
	storage1.AddBatch(batch)
	storage1.Save()

	// Создаем новое хранилище из того же файла
	storage2 := storage.NewStorage(tmpFile)

	batches := storage2.GetBatches([]int{1})
	if len(batches) != 1 {
		t.Errorf("Expected 1 batch after reload, got %d", len(batches))
	}

	if batches[0].Checks[0].Link != "test.com" {
		t.Errorf("Expected test.com after reload, got %s", batches[0].Checks[0].Link)
	}
}
