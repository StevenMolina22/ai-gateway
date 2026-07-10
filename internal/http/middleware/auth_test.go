package middleware

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stevenmolina22/gopher-gateway/internal/types"
)

func setupAuthApp(keys []string) *fiber.App {
	app := fiber.New()
	app.Use(Auth(keys))
	app.Get("/protected", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})
	return app
}

func TestAuth_ValidKey(t *testing.T) {
	app := setupAuthApp([]string{"key-1", "key-2"})

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer key-1")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

func TestAuth_SecondValidKey(t *testing.T) {
	app := setupAuthApp([]string{"key-1", "key-2"})

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer key-2")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}

func TestAuth_InvalidKey(t *testing.T) {
	app := setupAuthApp([]string{"key-1"})

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer wrong-key")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}

	var envelope types.ErrorEnvelope
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &envelope)
	if envelope.Error.Code != types.CodeUnauthorized {
		t.Errorf("code = %q", envelope.Error.Code)
	}
}

func TestAuth_MissingHeader(t *testing.T) {
	app := setupAuthApp([]string{"key-1"})

	req := httptest.NewRequest("GET", "/protected", nil)
	// No Authorization header

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
}

func TestAuth_MalformedHeader(t *testing.T) {
	app := setupAuthApp([]string{"key-1"})

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Basic dXNlcjpwYXNz")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
}

func TestAuth_EmptyBearerToken(t *testing.T) {
	app := setupAuthApp([]string{"key-1"})

	req := httptest.NewRequest("GET", "/protected", nil)
	req.Header.Set("Authorization", "Bearer ")

	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != 401 {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
}
