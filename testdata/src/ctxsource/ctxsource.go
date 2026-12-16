package ctxsource

import "context"

func New() context.Context { return context.Background() }

func Use(ctx context.Context) {}
