package main

import (
	"log"
	"os"

	"github.com/Vydeh07/meshery-workflow-poc/internal/activities"
	"github.com/Vydeh07/meshery-workflow-poc/internal/db"
	"github.com/Vydeh07/meshery-workflow-poc/internal/workflows"
	"github.com/joho/godotenv"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	godotenv.Load()

	database, err := db.GetDBSession()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	if err := db.Migrate(database); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database connected and migrated")

	c, err := client.Dial(client.Options{
		HostPort: os.Getenv("TEMPORAL_HOST"),
	})
	if err != nil {
		log.Fatalf("Failed to connect to Temporal: %v", err)
	}
	defer c.Close()

	act := &activities.Activities{DB: database}

	w := worker.New(c, "meshery-design", worker.Options{})
	w.RegisterWorkflow(workflows.DesignDeployWorkflow)
	w.RegisterActivity(act.ValidateDesign)
	w.RegisterActivity(act.ApplyDesign)
	w.RegisterActivity(act.VerifyDeployment)
	w.RegisterActivity(act.RollbackDesign)

	log.Println("Worker started on task queue: meshery-design")
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalf("Worker failed: %v", err)
	}
}
