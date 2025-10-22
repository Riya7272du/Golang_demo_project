package handlers

import (
	"context"
	"echo-app/models"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

type Handlers struct {
	redisClient *redis.Client
}

func NewHandlers(redisClient *redis.Client) *Handlers {
	return &Handlers{
		redisClient: redisClient,
	}
}

func (h *Handlers) saveTaskToRedis(task *models.Task) {
	if h.redisClient == nil {
		log.Println("Redis not available, skipping save")
		return
	}
	taskJSON, err := task.ToJSON()
	if err != nil {
		log.Printf("Error converting task to JSON: %v", err)
		return
	}
	ctx := context.Background()
	err = h.redisClient.Set(ctx, "task:"+task.ID, taskJSON, 12*time.Hour).Err()
	if err != nil {
		log.Printf("Error saving task to Redis: %v", err)
		return
	}
	err = h.redisClient.SAdd(ctx, "tasks:all", task.ID).Err()
	if err != nil {
		log.Printf("Error adding task to list: %v", err)
	}

	log.Printf("Task %s saved to Redis", task.ID)
}

func (h *Handlers) processTask(task *models.Task) {
	log.Printf(" Processing task: %s", task.ID)

	task.Status = "processing"
	h.saveTaskToRedis(task)

	processingTime := 2 * time.Second
	time.Sleep(processingTime)

	task.Status = "completed"
	h.saveTaskToRedis(task)

	log.Printf("Task completed: %s", task.ID)
}

func (h *Handlers) getTaskFromRedis(taskID string) (*models.Task, error) {
	if h.redisClient == nil {
		return nil, fmt.Errorf("redis not available")
	}

	ctx := context.Background()
	taskJSON, err := h.redisClient.Get(ctx, "task:"+taskID).Result()
	if err != nil {
		return nil, err
	}

	return models.FromJSON(taskJSON)
}

func (h *Handlers) HealthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status":  "healthy",
		"message": "simple echo app eith goroutines,channels and redis",
	})
}


func (h *Handlers) CreateTask(c echo.Context) error {
	// Read the raw body once and unmarshal to map for validation
	bodyBytes, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Failed to read request body",
		})
	}

	// Parse to map for field validation
	var rawData map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &rawData); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid JSON format",
		})
	}

	// Validate field names
	if err := models.ValidateTaskRequest(rawData); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	// Parse to actual struct
	var req models.TaskRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request format",
		})
	}

	if req.Title == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Title is required",
		})
	}

	task := &models.Task{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		Status:      "pending",
		CreatedAt:   time.Now(),
	}

	h.saveTaskToRedis(task)
	go h.processTask(task)

	log.Printf("Task created: %s", task.ID)

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Task created and being processed in background",
		"task":    task,
	})
}

func (h *Handlers) GetTask(c echo.Context) error {
	taskID := c.Param("id")

	task, err := h.getTaskFromRedis(taskID)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": "Task not found",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"task": task,
	})
}

func (h *Handlers) GetAllTasks(c echo.Context) error {
	taskChannel := make(chan *models.Task, 10)

	go h.fetchAllTasks(taskChannel)

	var tasks []*models.Task

	timeout := time.After(4 * time.Second)

	for {
		select {
		case task := <-taskChannel:
			if task == nil {
				goto done
			}
			tasks = append(tasks, task)
		case <-timeout:
			goto done
		}
	}

done:
	log.Printf(" Found %d tasks", len(tasks))

	return c.JSON(http.StatusOK, map[string]interface{}{
		"tasks": tasks,
		"count": len(tasks),
	})
}

func (h *Handlers) fetchAllTasks(taskChannel chan *models.Task) {
	defer close(taskChannel)

	if h.redisClient == nil {
		log.Println("Redis not available")
		return
	}

	ctx := context.Background()

	taskIDs, err := h.redisClient.SMembers(ctx, "tasks:all").Result()
	if err != nil {
		log.Printf("Error getting task IDs: %v", err)
		return
	}

	log.Printf(" Fetching %d tasks from Redis", len(taskIDs))

	for _, taskID := range taskIDs {
		task, err := h.getTaskFromRedis(taskID)
		if err != nil {
			log.Printf("Error getting task %s: %v", taskID, err)
			continue
		}
		taskChannel <- task
	}
}


func (h *Handlers) UpdateTask(c echo.Context) error {
	taskID := c.Param("id")

	// Read the raw body once
	bodyBytes, err := io.ReadAll(c.Request().Body)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Failed to read request body",
		})
	}

	// Parse to map for field validation
	var rawData map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &rawData); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid JSON format",
		})
	}

	// Validate field names
	if err := models.ValidateTaskUpdateRequest(rawData); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
	}

	// Parse to actual struct
	var updateReq models.TaskUpdateRequest
	if err := json.Unmarshal(bodyBytes, &updateReq); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid request format",
		})
	}

	// Rest of your existing code remains the same...
	taskChannel := make(chan *models.Task)
	errorChannel := make(chan error)
	resultChannel := make(chan *models.Task)

	defer close(taskChannel)
	defer close(errorChannel)
	defer close(resultChannel)

	go h.fetchTaskForUpdate(taskID, taskChannel, errorChannel)

	var currentTask *models.Task
	select {
	case currentTask = <-taskChannel:
		log.Printf("Found task to update: %s", taskID)
	case err := <-errorChannel:
		return c.JSON(http.StatusNotFound, map[string]string{
			"error": fmt.Sprintf("Task not found: %v", err),
		})
	case <-time.After(5 * time.Second):
		return c.JSON(http.StatusRequestTimeout, map[string]string{
			"error": "Timeout fetching task",
		})
	}

	go h.updateTaskInBackground(currentTask, updateReq, resultChannel, errorChannel)

	select {
	case updatedTask := <-resultChannel:
		log.Printf("Task updated successfully: %s", taskID)
		return c.JSON(http.StatusOK, map[string]interface{}{
			"message": "Task updated successfully",
			"task":    updatedTask,
		})
	case err := <-errorChannel:
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("Update failed: %v", err),
		})
	case <-time.After(5 * time.Second):
		return c.JSON(http.StatusRequestTimeout, map[string]string{
			"error": "Timeout updating task",
		})
	}
}

func (h *Handlers) fetchTaskForUpdate(taskID string, taskChannel chan *models.Task, errorChannel chan error) {
	log.Printf("Fetching task %s for update", taskID)

	task, err := h.getTaskFromRedis(taskID)
	if err != nil {
		log.Printf("Error fetching task: %v", err)
		errorChannel <- err
		return
	}
	taskChannel <- task
	log.Printf("Task sent through channel: %s", taskID)
}

func (h *Handlers) updateTaskInBackground(
	currentTask *models.Task,
	updateReq models.TaskUpdateRequest,
	resultChannel chan *models.Task,
	errorChannel chan error,
) {
	log.Printf(" Starting background update for task: %s", currentTask.ID)

	validationChannel := make(chan bool)

	go h.validateUpdate(updateReq, validationChannel)

	select {
	case isValid := <-validationChannel:
		if !isValid {
			errorChannel <- fmt.Errorf("validation failed")
			return
		}
	case <-time.After(1 * time.Second):
		errorChannel <- fmt.Errorf("validation timeout")
		return
	}

	if updateReq.Title != nil {
		currentTask.Title = *updateReq.Title
		log.Printf("Updated title: %s", *updateReq.Title)
	}

	if updateReq.Description != nil {
		currentTask.Description = *updateReq.Description
		log.Printf("Updated description: %s", *updateReq.Description)
	}

	if updateReq.Status != nil {
		validStatuses := []string{"pending", "processing", "completed", "cancelled"}
		isValidStatus := false
		for _, status := range validStatuses {
			if *updateReq.Status == status {
				isValidStatus = true
				break
			}
		}

		if !isValidStatus {
			errorChannel <- fmt.Errorf("invalid status: %s", *updateReq.Status)
			return
		}

		currentTask.Status = *updateReq.Status
		log.Printf(" Updated status: %s", *updateReq.Status)
	}

	h.saveTaskToRedis(currentTask)
	resultChannel <- currentTask
	log.Printf("Update completed and sent through channel")
}

func (h *Handlers) validateUpdate(
	updateReq models.TaskUpdateRequest,
	validationChannel chan bool,
) {
	log.Printf("Validating update request")

	if updateReq.Title != nil {
		if len(*updateReq.Title) == 0 {
			log.Printf("Validation failed: empty title")
			validationChannel <- false
			return
		}
		if len(*updateReq.Title) > 100 {
			log.Printf("Validation failed: title too long")
			validationChannel <- false
			return
		}
	}

	if updateReq.Description != nil {
		if len(*updateReq.Description) > 1000 {
			log.Printf("Validation failed: description too long")
			validationChannel <- false
			return
		}
	}

	log.Printf("Validation passed")
	validationChannel <- true
}
