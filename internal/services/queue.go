package services

import (
	"log"
	"sync"
)

type TaskType string

const (
	TaskPDFToDOC     TaskType = "pdf_to_doc"
	TaskImageCompress TaskType = "image_compress"
)

type Task struct {
	ID       string
	Type     TaskType
	InputPath  string
	OutputPath string
	Status   string // pending, running, done, failed
	Error    string
	Done     chan struct{}
}

type TaskQueue struct {
	tasks   map[string]*Task
	mu      sync.RWMutex
	sem     chan struct{}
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
