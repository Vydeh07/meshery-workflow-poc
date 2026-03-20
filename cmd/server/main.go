package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/Vydeh07/meshery-workflow-poc/internal/activities"
	"github.com/Vydeh07/meshery-workflow-poc/internal/db"
	"github.com/Vydeh07/meshery-workflow-poc/internal/workflows"
	"github.com/joho/godotenv"
	"go.temporal.io/sdk/client"
	"gorm.io/gorm"
)

var temporalClient client.Client
var database *gorm.DB

func main() {
	godotenv.Load()

	var err error
	database, err = db.GetDBSession()
	if err != nil {
		log.Fatalf("DB error: %v", err)
	}
	db.Migrate(database)

	temporalClient, err = client.Dial(client.Options{
		HostPort: os.Getenv("TEMPORAL_HOST"),
	})
	if err != nil {
		log.Fatalf("Temporal error: %v", err)
	}
	defer temporalClient.Close()

	http.HandleFunc("/designs/seed", seedDesign)
	http.HandleFunc("/designs/deploy", deployDesign)

	log.Println("Server running on :8090")
	http.ListenAndServe(":8090", nil)
}

func seedDesign(w http.ResponseWriter, r *http.Request) {
	design := db.Design{
		ID:          "design-001",
		Name:        "Nginx Deployment",
		Description: "Sample nginx design",
		Status:      "pending",
		Namespace:   "default",
	}
	database.Save(&design)
	json.NewEncoder(w).Encode(map[string]string{"status": "seeded", "id": design.ID})
}

func deployDesign(w http.ResponseWriter, r *http.Request) {
	req := activities.DeployRequest{
		DesignID:  "design-001",
		Namespace: "default",
	}

	run, err := temporalClient.ExecuteWorkflow(r.Context(), client.StartWorkflowOptions{
		ID:        "deploy-" + req.DesignID,
		TaskQueue: "meshery-design",
	}, workflows.DesignDeployWorkflow, req)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"workflow_id": run.GetID(),
		"run_id":      run.GetRunID(),
		"status":      "started",
	})
}
