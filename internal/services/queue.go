package services

import (
	"log"
	"sync"

	"bandao-backend/internal/config"
)

type TaskType string

const (
	TaskPDFToDOC      TaskType = "pdf_to_doc"
	TaskImageCompress TaskType = "image_compress"
	TaskConvert       TaskType = "convert"
)

type Task struct {
	ID           string
	Type         TaskType
	InputPath    string
	OutputPath   string
	OutputFormat string         // for TaskConvert: target format (e.g. "docx", "pdf")
	Cfg          *config.Config // needed for LibreOffice path
	Status       string         // pending, running, done, failed
	Error        string
	Done         chan struct{}
}

type TaskQueue struct {
	tasks map[string]*Task
	mu    sync.RWMutex
	sem   chan struct{}
}

func NewTaskQueue(maxConcurrent int) *TaskQueue {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	return &TaskQueue{
		tasks: make(map[string]*Task),
		sem:   make(chan struct{}, maxConcurrent),
	}
}

func (q *TaskQueue) Submit(task *Task) {
	q.mu.Lock()
	q.tasks[task.ID] = task
	q.mu.Unlock()

	q.sem <- struct{}{}
	go func() {
		defer func() { <-q.sem }()
		q.execute(task)
	}()
}

func (q *TaskQueue) Get(id string) *Task {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.tasks[id]
}

func (q *TaskQueue) execute(task *Task) {
	q.mu.Lock()
	task.Status = "running"
	q.mu.Unlock()

	var err error
	switch task.Type {
	case TaskPDFToDOC:
		err = convertPDFToDOC(task.InputPath, task.OutputPath)
	case TaskImageCompress:
		err = compressImage(task.InputPath, task.OutputPath)
	case TaskConvert:
		err = executeConvert(task)
	default:
		err = ErrUnsupportedTask
	}

	q.mu.Lock()
	if err != nil {
		task.Status = "failed"
		task.Error = err.Error()
		log.Printf("task %s failed: %v", task.ID, err)
	} else {
		task.Status = "done"
		log.Printf("task %s completed", task.ID)
	}
	q.mu.Unlock()

	close(task.Done)
}

func executeConvert(task *Task) error {
	if task.Cfg == nil {
		return ErrUnsupportedTask
	}
	return convertWithLibreOffice(task.Cfg, task.InputPath, task.OutputFormat, task.OutputPath)
}
