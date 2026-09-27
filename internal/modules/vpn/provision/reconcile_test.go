package provision

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

type reconcileController struct {
	calls       []string
	deployErr   error
	validateErr error
	reloadErr   error
}

func (c *reconcileController) Deploy(context.Context) error {
	c.calls = append(c.calls, "deploy")
	return c.deployErr
}

func (c *reconcileController) Validate(context.Context) error {
	c.calls = append(c.calls, "validate")
	return c.validateErr
}

func (c *reconcileController) Reload(context.Context) error {
	c.calls = append(c.calls, "reload")
	return c.reloadErr
}

func TestReconcilerDeploysValidatesAndReloads(t *testing.T) {
	controller := &reconcileController{}
	reconciler := NewReconciler(controller)

	if err := reconciler.Sync(context.Background()); err != nil {
		t.Fatalf("sync failed: %v", err)
	}

	want := []string{"deploy", "validate", "reload"}
	if !reflect.DeepEqual(controller.calls, want) {
		t.Fatalf("unexpected calls: got %v want %v", controller.calls, want)
	}
}

func TestReconcilerStopsWhenValidationFails(t *testing.T) {
	controller := &reconcileController{validateErr: errors.New("invalid config")}
	reconciler := NewReconciler(controller)

	if err := reconciler.Sync(context.Background()); err == nil {
		t.Fatal("expected validation error")
	}

	want := []string{"deploy", "validate"}
	if !reflect.DeepEqual(controller.calls, want) {
		t.Fatalf("unexpected calls: got %v want %v", controller.calls, want)
	}
}
