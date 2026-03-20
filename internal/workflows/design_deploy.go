package workflows

import (
	"time"

	"github.com/Vydeh07/meshery-workflow-poc/internal/activities"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func DesignDeployWorkflow(ctx workflow.Context, req activities.DeployRequest) error {
	v := workflow.GetVersion(ctx, "DesignDeployV1", workflow.DefaultVersion, 1)

	retryPolicy := &temporal.RetryPolicy{
		MaximumAttempts:    3,
		InitialInterval:    time.Second * 2,
		BackoffCoefficient: 2.0,
		MaximumInterval:    time.Minute * 5,
	}

	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute * 10,
		RetryPolicy:         retryPolicy,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	var act *activities.Activities

	if err := workflow.ExecuteActivity(ctx, act.ValidateDesign, req).Get(ctx, nil); err != nil {
		return err
	}

	if err := workflow.ExecuteActivity(ctx, act.ApplyDesign, req).Get(ctx, nil); err != nil {
		workflow.ExecuteActivity(ctx, act.RollbackDesign, req).Get(ctx, nil)
		return err
	}

	if v >= 1 {
		return workflow.ExecuteActivity(ctx, act.VerifyDeployment, req).Get(ctx, nil)
	}

	return nil
}
