package response_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/yourname/go-fiber-template/pkg/response"
)

func newApp(h func(c *fiber.Ctx) error) *fiber.App {
	app := fiber.New()
	app.Get("/test", h)
	return app
}

func doGet(t *testing.T, app *fiber.App) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func decodeJSON(t *testing.T, resp *http.Response) map[string]interface{} {
	t.Helper()
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("decodeJSON: %v — body: %s", err, string(b))
	}
	return m
}

func TestOK(t *testing.T) {
	resp := doGet(t, newApp(func(c *fiber.Ctx) error {
		return response.OK(c, map[string]string{"key": "value"})
	}))
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	if decodeJSON(t, resp)["success"] != true {
		t.Error("expected success=true")
	}
}

func TestCreated(t *testing.T) {
	resp := doGet(t, newApp(func(c *fiber.Ctx) error {
		return response.Created(c, nil)
	}))
	if resp.StatusCode != 201 {
		t.Errorf("expected 201, got %d", resp.StatusCode)
	}
}

func TestBadRequest(t *testing.T) {
	resp := doGet(t, newApp(func(c *fiber.Ctx) error {
		return response.BadRequest(c, "invalid input")
	}))
	if resp.StatusCode != 400 {
		t.Errorf("expected 400, got %d", resp.StatusCode)
	}
	body := decodeJSON(t, resp)
	if body["error"] != "invalid input" {
		t.Errorf("expected 'invalid input', got %v", body["error"])
	}
}

func TestUnauthorized(t *testing.T) {
	resp := doGet(t, newApp(func(c *fiber.Ctx) error { return response.Unauthorized(c) }))
	if resp.StatusCode != 401 {
		t.Errorf("expected 401, got %d", resp.StatusCode)
	}
}

func TestNotFound(t *testing.T) {
	resp := doGet(t, newApp(func(c *fiber.Ctx) error { return response.NotFound(c, "user") }))
	if resp.StatusCode != 404 {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
	if decodeJSON(t, resp)["error"] != "user not found" {
		t.Error("expected 'user not found'")
	}
}

func TestPaginated(t *testing.T) {
	resp := doGet(t, newApp(func(c *fiber.Ctx) error {
		return response.Paginated(c, []string{"a", "b"}, 1, 10, 2)
	}))
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
	meta := decodeJSON(t, resp)["meta"].(map[string]interface{})
	if meta["total"] != float64(2) {
		t.Errorf("expected total=2, got %v", meta["total"])
	}
	if meta["total_pages"] != float64(1) {
		t.Errorf("expected total_pages=1, got %v", meta["total_pages"])
	}
}

func TestInternalError(t *testing.T) {
	resp := doGet(t, newApp(func(c *fiber.Ctx) error { return response.InternalError(c) }))
	if resp.StatusCode != 500 {
		t.Errorf("expected 500, got %d", resp.StatusCode)
	}
}
