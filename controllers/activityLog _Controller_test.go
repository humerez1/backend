package controllers

import (
	"templates/models"
	"testing"
	"time"

	"gorm.io/datatypes"
)

// MockActivityLogService simula el servicio real
type MockActivityLogService struct {
	PostCalled bool
	Received   *models.ActivityLog
	ReturnErr  error
}

func (m *MockActivityLogService) GetTemplate(template *models.Template, entityID uint) error {
	return nil // No se usa aquí
}

func (m *MockActivityLogService) PostActivityLog(activityLog *models.ActivityLog) error {
	m.PostCalled = true
	m.Received = activityLog
	return m.ReturnErr
}

func TestActivityLogController_ActivityLog_(t *testing.T) {
	mockService := &MockActivityLogService{}
	controller := &ActivityLogController{
		ActivityLog: mockService,
	}

	userID := uint(1)
	action := "create"
	entityType := "template"
	entityID := uint(10)
	properties := datatypes.JSON(`{"key":"value"}`)
	description := "Test entry"

	err := controller.ActivityLog_(userID, action, entityType, entityID, properties, description)
	if err != nil {
		t.Errorf("Expected nil error, got %v", err)
	}

	if !mockService.PostCalled {
		t.Errorf("Expected PostActivityLog to be called")
	}

	if mockService.Received == nil {
		t.Errorf("Expected activity log to be passed")
		return
	}

	log := mockService.Received

	if log.UserID != userID {
		t.Errorf("Expected UserID %v, got %v", userID, log.UserID)
	}
	if log.Action != action {
		t.Errorf("Expected Action %v, got %v", action, log.Action)
	}
	if log.EntityType != entityType {
		t.Errorf("Expected EntityType %v, got %v", entityType, log.EntityType)
	}
	if log.EntityID != entityID {
		t.Errorf("Expected EntityID %v, got %v", entityID, log.EntityID)
	}
	if string(log.Properties) != string(properties) {
		t.Errorf("Expected Properties %s, got %s", properties, log.Properties)
	}
	if log.Description != description {
		t.Errorf("Expected Description %v, got %v", description, log.Description)
	}
	if log.Timestamp.IsZero() {
		t.Errorf("Expected non-zero Timestamp")
	}
	if time.Since(log.Timestamp) > 5*time.Second {
		t.Errorf("Timestamp too old: %v", log.Timestamp)
	}
}
