package domain

import (
	"context"
	"time"
)

type Clock interface{ Now() time.Time }
type RealClock struct{}

func (RealClock) Now() time.Time { return time.Now().UTC() }

func ContextActive(ctx context.Context) bool { return ctx.Err() == nil }
