package activities

import (
	"context"
	"fmt"
	"time"

	"github.com/Vydeh07/meshery-workflow-poc/internal/db"
	"gorm.io/gorm"
)

type Activities struct {
	DB *gorm.DB
}

type DeployRequest struct {
	DesignID  string
	Namespace string
}

func (a *Activities) ValidateDesign(ctx context.Context, req DeployRequest) error {
	var design db.Design
	result := a.DB.First(&design, "id = ?", req.DesignID)
	if result.Error != nil {
		return fmt.Errorf("design %s not found: %w", req.DesignID, result.Error)
	}
	fmt.Printf("[ValidateDesign] Design %s validated successfully\n", req.DesignID)
	return nil
}

func (a *Activities) ApplyDesign(ctx context.Context, req DeployRequest) error {
	time.Sleep(2 * time.Second) // simulate K8s apply
	result := a.DB.Model(&db.Design{}).Where("id = ?", req.DesignID).Update("status", "applying")
	if result.Error != nil {
		return fmt.Errorf("failed to update design status: %w", result.Error)
	}
	fmt.Printf("[ApplyDesign] Design %s applied to namespace %s\n", req.DesignID, req.Namespace)
	return nil
}

func (a *Activities) VerifyDeployment(ctx context.Context, req DeployRequest) error {
	time.Sleep(1 * time.Second) // simulate health check
	result := a.DB.Model(&db.Design{}).Where("id = ?", req.DesignID).Update("status", "deployed")
	if result.Error != nil {
		return fmt.Errorf("failed to verify deployment: %w", result.Error)
	}
	fmt.Printf("[VerifyDeployment] Design %s deployment verified\n", req.DesignID)
	return nil
}

func (a *Activities) RollbackDesign(ctx context.Context, req DeployRequest) error {
	result := a.DB.Model(&db.Design{}).Where("id = ?", req.DesignID).Update("status", "failed")
	if result.Error != nil {
		return fmt.Errorf("failed to rollback: %w", result.Error)
	}
	fmt.Printf("[RollbackDesign] Design %s rolled back\n", req.DesignID)
	return nil
}
