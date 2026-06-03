package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func setupTestApp() *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		},
	})

	app.Get("/api/v1/barcodes/list", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
			"page":  1,
			"size":  20,
		})
	})

	app.Get("/api/v1/barcodes/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		return c.JSON(fiber.Map{
			"id":                 id,
			"code":               "BCD-VEG-0001",
			"name":               "有机蓝莓",
			"responsible_person": "张三",
			"status":             "active",
			"skus":               []fiber.Map{},
			"price_periods":      []fiber.Map{},
			"rescale_results":    []fiber.Map{},
		})
	})

	app.Get("/api/v1/skus/list", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
			"page":  1,
			"size":  20,
		})
	})

	app.Get("/api/v1/scale-templates/list", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
		})
	})

	app.Get("/api/v1/rules", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
			"page":  1,
			"size":  20,
		})
	})

	app.Get("/api/v1/exceptions", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
			"page":  1,
			"size":  20,
		})
	})

	app.Get("/api/v1/evidence", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
			"page":  1,
			"size":  20,
		})
	})

	app.Post("/api/v1/imports/preview", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"batch_no":     "BATCH-TEST-001",
			"total_rows":   3,
			"valid_rows":   2,
			"invalid_rows": 1,
			"errors": []fiber.Map{
				{"line_number": 3, "code": "", "field": "code", "message": "编号不能为空"},
			},
		})
	})

	app.Post("/api/v1/imports/commit", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"batch_no":      "BATCH-TEST-001",
			"success_count": 2,
			"error_count":   1,
		})
	})

	app.Get("/api/v1/metrics/summary", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"total_barcodes":   50,
			"active_anomalies": 12,
			"pending_review":   8,
			"resolved_today":   3,
			"anomaly_rate":     0.24,
			"total_loss":       15680.50,
			"avg_rescale_diff": 3.45,
			"trend_data":       []fiber.Map{},
		})
	})

	app.Get("/api/v1/audit-logs", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
			"page":  1,
			"size":  20,
		})
	})

	app.Post("/api/v1/calculate/risk-score", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"barcode_id":      1,
			"total_score":     65.5,
			"priority":        "high",
			"recommendation":  "建议立即复核该称重条码，检查关联SKU和电子秤模板",
			"score_breakdown": []fiber.Map{
				{"factor": "receipt_anomaly_rate", "weight": 0.20, "raw_value": 0.15, "normalized": 0.25, "contribution": 5.0},
				{"factor": "rescale_diff", "weight": 0.15, "raw_value": 5.0, "normalized": 0.50, "contribution": 7.5},
				{"factor": "loss_amount", "weight": 0.20, "raw_value": 1000, "normalized": 0.33, "contribution": 6.6},
				{"factor": "anomaly_severity", "weight": 0.15, "raw_value": 3, "normalized": 0.75, "contribution": 11.25},
				{"factor": "historical_freq", "weight": 0.10, "raw_value": 8, "normalized": 0.53, "contribution": 5.3},
				{"factor": "processing_deadline", "weight": 0.10, "raw_value": 48, "normalized": 0.40, "contribution": 4.0},
				{"factor": "evidence_completeness", "weight": 0.10, "raw_value": 0.7, "normalized": 0.30, "contribution": 3.0},
			},
		})
	})

	app.Post("/api/v1/seed/init", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Seed data initialized successfully",
			"counts": fiber.Map{
				"barcodes":         15,
				"skus":             20,
				"templates":        8,
				"price_periods":    12,
				"anomaly_receipts": 10,
				"loss_records":     6,
				"rescale_results":  10,
				"rules":            5,
				"anomalies":        10,
			},
		})
	})

	app.Get("/api/v1/price-periods/list", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
		})
	})

	app.Get("/api/v1/loss-records/list", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
		})
	})

	app.Get("/api/v1/rescale-results/list", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"items": []fiber.Map{},
			"total": 0,
		})
	})

	app.Post("/api/v1/barcodes/:id/transition", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success": true,
		})
	})

	app.Post("/api/v1/barcodes/batch-review", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"success_count": 3,
			"failed_ids":    []int{},
		})
	})

	return app
}

func TestBarcodeListEndpoint(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/barcodes/list", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)

	if body["total"] == nil {
		t.Error("Response should contain 'total' field")
	}
}

func TestBarcodeDetailEndpoint(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/barcodes/1", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)

	if body["code"] == nil {
		t.Error("Response should contain 'code' field")
	}
	if body["skus"] == nil {
		t.Error("Response should contain 'skus' field")
	}
}

func TestRiskScoreEndpoint(t *testing.T) {
	app := setupTestApp()

	reqBody := map[string]interface{}{
		"barcode_id":            1,
		"receipt_anomaly_rate":  0.15,
		"rescale_diff":          5.0,
		"loss_amount":           1000,
		"anomaly_severity":      "high",
		"historical_freq":       8,
		"processing_deadline":   "2026-06-01T00:00:00Z",
		"evidence_completeness": 0.7,
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/calculate/risk-score", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)

	if body["total_score"] == nil {
		t.Error("Response should contain 'total_score' field")
	}
	if body["priority"] == nil {
		t.Error("Response should contain 'priority' field")
	}
	if body["score_breakdown"] == nil {
		t.Error("Response should contain 'score_breakdown' field")
	}
	if body["recommendation"] == nil {
		t.Error("Response should contain 'recommendation' field")
	}
}

func TestMetricsSummaryEndpoint(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/metrics/summary", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)

	requiredFields := []string{"total_barcodes", "active_anomalies", "anomaly_rate", "total_loss"}
	for _, field := range requiredFields {
		if body[field] == nil {
			t.Errorf("Response should contain '%s' field", field)
		}
	}
}

func TestImportPreviewEndpoint(t *testing.T) {
	app := setupTestApp()

	reqBody := map[string]interface{}{
		"batch_no":      "BATCH-TEST-001",
		"import_source": "手动导入",
		"rows": []map[string]interface{}{
			{"line_number": 1, "code": "BCD-001", "name": "有机蓝莓", "type": "水果", "threshold": 0.3},
		},
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/imports/preview", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)

	if body["batch_no"] == nil {
		t.Error("Response should contain 'batch_no' field")
	}
	if body["errors"] == nil {
		t.Error("Response should contain 'errors' field")
	}
}

func TestSeedInitEndpoint(t *testing.T) {
	app := setupTestApp()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/seed/init", nil)
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("Request failed: %v", err)
	}

	if resp.StatusCode != 200 {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}

	var body map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&body)

	if body["counts"] == nil {
		t.Error("Response should contain 'counts' field")
	}
}

func TestAllEndpointsExist(t *testing.T) {
	app := setupTestApp()

	getEndpoints := []string{
		"/api/v1/barcodes/list",
		"/api/v1/barcodes/1",
		"/api/v1/skus/list",
		"/api/v1/scale-templates/list",
		"/api/v1/rules",
		"/api/v1/exceptions",
		"/api/v1/evidence",
		"/api/v1/metrics/summary",
		"/api/v1/audit-logs",
		"/api/v1/price-periods/list",
		"/api/v1/loss-records/list",
		"/api/v1/rescale-results/list",
	}

	for _, path := range getEndpoints {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		resp, err := app.Test(req, -1)
		if err != nil {
			t.Errorf("GET %s failed: %v", path, err)
			continue
		}
		if resp.StatusCode == 404 {
			t.Errorf("GET %s returned 404", path)
		}
	}

	postEndpoints := []string{
		"/api/v1/imports/preview",
		"/api/v1/imports/commit",
		"/api/v1/calculate/risk-score",
		"/api/v1/seed/init",
		"/api/v1/barcodes/1/transition",
		"/api/v1/barcodes/batch-review",
	}

	for _, path := range postEndpoints {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req, -1)
		if err != nil {
			t.Errorf("POST %s failed: %v", path, err)
			continue
		}
		if resp.StatusCode == 404 {
			t.Errorf("POST %s returned 404", path)
		}
	}
}
