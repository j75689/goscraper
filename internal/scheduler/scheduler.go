package scheduler

import (
	"context"
	"sync"
	"time"

	"github.com/j75689/goscraper/internal/config"
	"github.com/j75689/goscraper/internal/downloader"
	"github.com/j75689/goscraper/internal/logger"
	"github.com/j75689/goscraper/internal/pipeline"
	"github.com/j75689/goscraper/internal/resolver"
)

// Scheduler manages the worker pool and task distribution
type Scheduler struct {
	config      *config.Config
	downloader  *downloader.Downloader
	transformer *pipeline.Transformer
	tasks       chan config.TaskConfig
	wg          sync.WaitGroup
	
	results     []map[string]interface{}
	resultsMu   sync.Mutex
}

// New creates a new Scheduler instance
func New(cfg *config.Config) *Scheduler {
	return &Scheduler{
		config:      cfg,
		downloader:  downloader.New(),
		transformer: pipeline.NewTransformer(),
		tasks:       make(chan config.TaskConfig, len(cfg.Tasks)), // Buffered channel to hold all initial tasks
		results:     make([]map[string]interface{}, 0, len(cfg.Tasks)),
	}
}

// Start spins up the worker pool and begins processing tasks
func (s *Scheduler) Start(ctx context.Context) {
	// Determine concurrency level
	concurrency := s.config.Global.MaxConcurrency
	if concurrency <= 0 {
		concurrency = 1 // Default fallback
	}

	logger.Log.Infow("Starting scheduler", "workers", concurrency)

	// 1. Spin up workers
	for i := 1; i <= concurrency; i++ {
		s.wg.Add(1)
		go s.worker(ctx, i)
	}

	// 2. Queue all tasks
	for _, task := range s.config.Tasks {
		s.tasks <- task
	}
	close(s.tasks) // No more tasks will be added to this batch
}

// Wait blocks until all workers finish
func (s *Scheduler) Wait() {
	s.wg.Wait()
	logger.Log.Info("All tasks completed.")
}

// GetResults returns the collected results after processing
func (s *Scheduler) GetResults() []map[string]interface{} {
	return s.results
}

// worker represents a single goroutine processing tasks
func (s *Scheduler) worker(ctx context.Context, workerID int) {
	defer s.wg.Done()

	logger.Log.Debugw("Worker started", "worker_id", workerID)

	for task := range s.tasks {
		// Check for context cancellation before processing
		select {
		case <-ctx.Done():
			logger.Log.Infow("Worker shutting down gracefully", "worker_id", workerID, "task_id", task.TaskID)
			return
		default:
		}

		s.processTask(ctx, workerID, task)
	}
	logger.Log.Debugw("Worker finished", "worker_id", workerID)
}

func (s *Scheduler) processTask(ctx context.Context, workerID int, task config.TaskConfig) {
	logger.Log.Infow("Processing task", "worker_id", workerID, "task_id", task.TaskID, "url", task.URL)

	// Rate Limiting / Delay
	if task.Delay > 0 {
		logger.Log.Debugw("Sleeping before task", "task_id", task.TaskID, "delay_ms", task.Delay)
		time.Sleep(time.Duration(task.Delay) * time.Millisecond)
	}

	// Execute Download
	data, err := s.downloader.Download(ctx, task, s.config.Global.Headers)
	if err != nil {
		logger.Log.Errorw("Task failed during download", "task_id", task.TaskID, "error", err)
		return
	}

	// 1. Get Resolver based on parser_type
	res, err := resolver.GetResolver(task.ParserType)
	if err != nil {
		logger.Log.Errorw("Failed to get resolver", "task_id", task.TaskID, "parser_type", task.ParserType, "error", err)
		return
	}

	// 2. Extract Data
	result, err := res.Resolve(data, task.Fields)
	if err != nil {
		logger.Log.Errorw("Failed to parse data", "task_id", task.TaskID, "error", err)
		return
	}

	// 3. Process Data through Pipeline (Sanitize & Normalize)
	cleanedResult := s.transformer.Process(result, task.Fields)

	// Inject metadata
	cleanedResult["_meta"] = map[string]interface{}{
		"task_id": task.TaskID,
	}

	// 4. Store Result securely
	s.resultsMu.Lock()
	s.results = append(s.results, cleanedResult)
	s.resultsMu.Unlock()

	logger.Log.Infow("Data parsed and cleaned successfully", "task_id", task.TaskID, "extracted_fields", len(cleanedResult))
}

