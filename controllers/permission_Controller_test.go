package controllers

import (
	"errors"
	"templates/models"
	"testing"

	"encoding/json"
	"net/http/httptest"

	"github.com/gofiber/fiber/v2"
)

type mockPermissionsService struct {
	ShouldFail bool
}

func (m *mockPermissionsService) GetAllPermissions() ([]models.Permission, error) {
	if m.ShouldFail {
		return nil, errors.New("simulated error")
	}
	return []models.Permission{
		{Id: 1, Name: "view_users"},
		{Id: 2, Name: "edit_users"},
	}, nil
}

func TestPermissionsController_AllPermissions_Success(t *testing.T) {
	app := fiber.New()

	controller := &PermissionsController{
		Service: &mockPermissionsService{},
	}

	app.Get("/permissions", controller.AllPermissions)

	req := httptest.NewRequest("GET", "/permissions", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Error("Request failed:", err)
		return
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
		return
	}

	var body map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		t.Error("Failed to decode response body:", err)
		return
	}

	if body["success"] != true {
		t.Error("Expected success true, got false")
	}

	if body["message"] != "Permissions retrieved successfully" {
		t.Errorf("Unexpected message: %v", body["message"])
	}

	data, ok := body["data"].([]interface{})
	if !ok || len(data) != 2 {
		t.Errorf("Expected 2 permissions, got %v", data)
	}
}

func TestPermissionsController_AllPermissions_Failure(t *testing.T) {
	app := fiber.New()

	controller := &PermissionsController{
		Service: &mockPermissionsService{ShouldFail: true},
	}

	app.Get("/permissions", controller.AllPermissions)

	req := httptest.NewRequest("GET", "/permissions", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Error("Request failed:", err)
		return
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", resp.StatusCode)
		return
	}

	var body map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&body)
	if err != nil {
		t.Error("Failed to decode response body:", err)
		return
	}

	if body["success"] != false {
		t.Error("Expected success false, got true")
	}

	if body["message"] != "Error retrieving permissions" {
		t.Errorf("Unexpected message: %v", body["message"])
	}

	if body["data"] != nil {
		t.Errorf("Expected data nil, got %v", body["data"])
	}
}
