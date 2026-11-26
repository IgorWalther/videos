package _1_count

import (
	"context"
	"time"
)

type Cron interface {
	Run(ctx context.Context, action func(), next func() time.Duration)
}

var _ Cron = (*cronImpl)(nil)

type cronImpl struct {
}

func New() *cronImpl {
	return &cronImpl{}
}

func (c *cronImpl) Run(ctx context.Context, action func(), next func() time.Duration) {
	var t *time.Timer

	t = time.AfterFunc(next(), func() {
		select {
		case <-ctx.Done():
			return
		default:
			action()
			t.Reset(next())
		}
	})

	<-ctx.Done()
}
