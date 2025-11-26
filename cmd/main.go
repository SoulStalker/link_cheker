package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/SoulStalker/link_checker/internal/models"
	"github.com/SoulStalker/link_checker/internal/service"
	"github.com/SoulStalker/link_checker/internal/storage"
	"github.com/SoulStalker/link_checker/pkg/pdf"
)

// Server - веб-сервер
type Server struct {
	Storage    *storage.Storage
	httpServer *http.Server
	wg         sync.WaitGroup
}

// NewServer создает новый сервер
func NewServer(addr string, storage *storage.Storage) *Server {
	s := &Server{
		Storage: storage,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/check", s.handleCheck)
	mux.HandleFunc("/report", s.handleReport)
	mux.HandleFunc("/health", s.handleHealth)

	s.httpServer = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	return s
}

// handleCheck ручка для проверки ссылок
func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	if len(req.Links) == 0 {
		http.Error(w, "No links provided", http.StatusBadRequest)
		return
	}

	batch := &models.CheckBatch{
		Checks:    make([]models.LinkCheck, 0, len(req.Links)),
		Timestamp: time.Now(),
	}

	results := make(map[string]string)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, link := range req.Links {
		wg.Add(1)
		go func(l string) {
			defer wg.Done()
			status := service.CheckLink(l)

			mu.Lock()
			results[l] = status
			batch.Checks = append(batch.Checks, models.LinkCheck{
				Link:      l,
				Status:    status,
				Timestamp: time.Now(),
			})
			mu.Unlock()
		}(link)
	}

	wg.Wait()

	s.Storage.AddBatch(batch)

	resp := models.CheckResponse{
		Links:    results,
		LinksNum: batch.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleReport генерирует PDF-отчет
func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.ReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	if len(req.LinksList) == 0 {
		http.Error(w, "No batch IDs provided", http.StatusBadRequest)
		return
	}

	stBatches := s.Storage.GetBatches(req.LinksList)
	if len(stBatches) == 0 {
		http.Error(w, "No batches found", http.StatusNotFound)
		return
	}

	var out []pdf.Batch
	for _, b := range stBatches {
		var checks []pdf.Check
		for _, c := range b.Checks {
			checks = append(checks, pdf.Check{
				Link:   c.Link,
				Status: c.Status,
			})
		}
		out = append(out, pdf.Batch{
			ID:        b.ID,
			Timestamp: b.Timestamp,
			Checks:    checks,
		})
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=report.pdf")

	if err := pdf.Generate(w, out); err != nil {
		log.Printf("Error generating PDF: %v\n", err)
		http.Error(w, "Error generating report", http.StatusInternalServerError)
		return
	}
}

// handleHealth проверка состояния сервера
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// Start запускает сервер
func (s *Server) Start() error {
	log.Printf("Starting server on %s\n", s.httpServer.Addr)
	return s.httpServer.ListenAndServe()
}

// Shutdown останавливает сервер gracefully
func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down server...")

	if err := s.httpServer.Shutdown(ctx); err != nil {
		return err
	}

	s.wg.Wait()

	if err := s.Storage.Save(); err != nil {
		log.Printf("Error saving storage during shutdown: %v\n", err)
		return err
	}

	log.Println("Server stopped gracefully")
	return nil
}

func main() {
	storage := storage.NewStorage("storage.json")
	server := NewServer(":8080", storage)

	// Канал для сигналов остановки
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Запускаем сервер в отдельной горутине
	go func() {
		if err := server.Start(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v\n", err)
		}
	}()

	log.Println("Server is running. Press Ctrl+C to stop.")

	// Ждем сигнал остановки
	<-stop

	// Даем 30 секунд на graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Shutdown error: %v\n", err)
	}
}
