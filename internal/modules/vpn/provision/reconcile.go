package provision

import (
	"context"
	"sync"
)

type Reconciler struct {
	xray interface {
		Deploy(context.Context) error
		Validate(context.Context) error
		Reload(context.Context) error
	}
	mu sync.Mutex
}

func NewReconciler(
	controller interface {
		Deploy(context.Context) error
		Validate(context.Context) error
		Reload(context.Context) error
	},
) *Reconciler {

	return &Reconciler{
		xray: controller,
	}
}

func (r *Reconciler) Sync(
	ctx context.Context,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if err := r.xray.Deploy(ctx); err != nil {
		return err
	}

	if err := r.xray.Validate(ctx); err != nil {
		return err
	}

	return r.xray.Reload(ctx)
}
