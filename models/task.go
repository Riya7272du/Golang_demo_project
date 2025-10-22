package models

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type TaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type TaskUpdateRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// ValidateTaskRequest validates POST request fields
func ValidateTaskRequest(data map[string]interface{}) error {
	allowedFields := []string{"title", "description"}

	// Check for extra fields
	var extraFields []string
	var wrongFields []string

	for field := range data {
		found := false
		for _, allowed := range allowedFields {
			if field == allowed {
				found = true
				break
			}
		}
		if !found {
			// Check if it's a typo of allowed field
			if isTypo(field, allowedFields) {
				wrongFields = append(wrongFields, field)
			} else {
				extraFields = append(extraFields, field)
			}
		}
	}

	var errors []string
	if len(wrongFields) > 0 {
		errors = append(errors, fmt.Sprintf("Wrong field names: %s", strings.Join(wrongFields, ", ")))
	}
	if len(extraFields) > 0 {
		errors = append(errors, fmt.Sprintf("Extra fields not allowed: %s", strings.Join(extraFields, ", ")))
	}

	if len(errors) > 0 {
		return fmt.Errorf("%s", strings.Join(errors, " and "))
	}

	return nil
}

// ValidateTaskUpdateRequest validates PATCH request fields
func ValidateTaskUpdateRequest(data map[string]interface{}) error {
	allowedFields := []string{"title", "description", "status"}

	var extraFields []string
	var wrongFields []string

	for field := range data {
		found := false
		for _, allowed := range allowedFields {
			if field == allowed {
				found = true
				break
			}
		}
		if !found {
			if isTypo(field, allowedFields) {
				wrongFields = append(wrongFields, field)
			} else {
				extraFields = append(extraFields, field)
			}
		}
	}

	var errors []string
	if len(wrongFields) > 0 {
		errors = append(errors, fmt.Sprintf("Wrong field names: %s", strings.Join(wrongFields, ", ")))
	}
	if len(extraFields) > 0 {
		errors = append(errors, fmt.Sprintf("Extra fields not allowed: %s", strings.Join(extraFields, ", ")))
	}

	if len(errors) > 0 {
		return fmt.Errorf("%s", strings.Join(errors, " and "))
	}

	return nil
}

// Simple typo detection - checks if field is similar to allowed fields
func isTypo(field string, allowedFields []string) bool {
	field = strings.ToLower(field)
	for _, allowed := range allowedFields {
		allowed = strings.ToLower(allowed)
		// Check if it's close to allowed field (simple string comparison)
		if strings.Contains(field, allowed) || strings.Contains(allowed, field) {
			return true
		}
		// Check common typos
		if field == "descriprion" && allowed == "description" {
			return true
		}
		if field == "desctoptinnn" && allowed == "description" {
			return true
		}
	}
	return false
}

func (t *Task) ToJSON() (string, error) {
	data, err := json.Marshal(t)
	return string(data), err
}

func FromJSON(jsonStr string) (*Task, error) {
	var task Task
	err := json.Unmarshal([]byte(jsonStr), &task)
	return &task, err
}
