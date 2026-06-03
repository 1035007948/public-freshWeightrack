package main

import (
	"log"
	"os"

	"fresh-weightrack/backend/src/models"
	"fresh-weightrack/backend/src/repositories"
	"fresh-weightrack/backend/src/routes"
	"fresh-weightrack/backend/src/seed"
	"fresh-weightrack/backend/src/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost port=5432 user=weightrack password=weightrack123 dbname=weightrack sslmode=disable"
	}

	db, err := models.InitDB(dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := models.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	barcodeRepo := repositories.NewBarcodeRepo(db)
	skuRepo := repositories.NewSKURepo(db)
	templateRepo := repositories.NewTemplateRepo(db)
	priceRepo := repositories.NewPricePeriodRepo(db)
	anomalyRepo := repositories.NewAnomalyRepo(db)
	evidenceRepo := repositories.NewEvidenceRepo(db)
	lossRepo := repositories.NewLossRepo(db)
	rescaleRepo := repositories.NewRescaleRepo(db)
	ruleRepo := repositories.NewRuleRepo(db)
	auditRepo := repositories.NewAuditRepo(db)

	barcodeService := services.NewBarcodeService(
		barcodeRepo, skuRepo, priceRepo, rescaleRepo, auditRepo,
		anomalyRepo, templateRepo, evidenceRepo,
	)
	calcService := services.NewCalcService()
	importService := services.NewImportService(
		barcodeRepo, skuRepo, templateRepo, ruleRepo, auditRepo,
	)
	metricsService := services.NewMetricsService(
		barcodeRepo, anomalyRepo, lossRepo, rescaleRepo,
	)
	stateMachine := services.NewStateMachine(auditRepo, rescaleRepo)

	app := fiber.New(fiber.Config{
		AppName: "Fresh WeighTrack API",
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept",
	}))

	handler := routes.NewRouteHandler(
		barcodeService, calcService, importService, metricsService, stateMachine,
		barcodeRepo, skuRepo, templateRepo, priceRepo, anomalyRepo,
		evidenceRepo, lossRepo, rescaleRepo, ruleRepo, auditRepo,
	)
	handler.RegisterRoutes(app)

	app.Post("/api/seed", func(c *fiber.Ctx) error {
		counts, err := seed.RunSeed(db)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{
			"message": "seed data initialized",
			"counts":  counts,
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
