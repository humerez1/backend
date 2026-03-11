package routes

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func Test_RoutesExist(t *testing.T) {
	app := fiber.New()
	Setup(app) // esto registra todas tus rutas

	tests := []struct {
		method string
		route  string
		status int
	}{
		// Auth routes

		{"POST", "/api/v1/register", fiber.StatusBadRequest},
		{"POST", "/api/v1/login", fiber.StatusBadRequest},
		{"GET", "/api/v1/user", fiber.StatusUnauthorized},

		// Users
		{"GET", "/api/v1/users", fiber.StatusUnauthorized},
		{"POST", "/api/v1/users", fiber.StatusUnauthorized},
		{"GET", "/api/v1/users/1", fiber.StatusUnauthorized},
		{"PUT", "/api/v1/users/1", fiber.StatusUnauthorized},
		{"DELETE", "/api/v1/users/1", fiber.StatusUnauthorized},
		{"PATCH", "/api/v1/users/1", fiber.StatusUnauthorized},

		// Roles
		{"GET", "/api/v1/roles", fiber.StatusUnauthorized},
		{"POST", "/api/v1/roles", fiber.StatusUnauthorized},
		{"GET", "/api/v1/roles/1", fiber.StatusUnauthorized},
		{"PUT", "/api/v1/roles/1", fiber.StatusUnauthorized},
		{"DELETE", "/api/v1/roles/1", fiber.StatusUnauthorized},
		{"PATCH", "/api/v1/roles/1", fiber.StatusUnauthorized},

		// Templates
		{"POST", "/api/v1/templates/getcomponents/", fiber.StatusUnauthorized},
		{"GET", "/api/v1/templates/gettemplates/", fiber.StatusUnauthorized},
		{"GET", "/api/v1/templates/gettemplates/example", fiber.StatusUnauthorized},
		{"POST", "/api/v1/templates/templatesave/", fiber.StatusUnauthorized},

		// Misc
		{"POST", "/api/v1/getPdf", fiber.StatusUnauthorized},
		{"GET", "/api/v1/getWidget", fiber.StatusUnauthorized},

		// Warehouses
		{"GET", "/api/v1/warehouses", fiber.StatusUnauthorized},
		{"POST", "/api/v1/warehouses", fiber.StatusUnauthorized},
		{"PUT", "/api/v1/warehouses/1", fiber.StatusUnauthorized},
		{"DELETE", "/api/v1/warehouses/1", fiber.StatusUnauthorized},
		{"PATCH", "/api/v1/warehouses/1", fiber.StatusUnauthorized},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(tt.method, tt.route, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Errorf("Route %s %s failed: %v", tt.method, tt.route, err)
			continue
		}

		if resp.StatusCode != tt.status {
			t.Errorf("Expected %d for %s %s, got %d", tt.status, tt.method, tt.route, resp.StatusCode)
		}
	}
}
