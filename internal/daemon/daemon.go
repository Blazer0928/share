package daemon

import (
	"context"

	"github.com/Blazer0928/share/internal/config"
	"github.com/Blazer0928/share/internal/logger"
)

type Daemon struct {
	cfg *config.Config

	log *logger.Logger

	ctx context.Context

	cancel context.CancelFunc
}

func New(
	cfg *config.Config,
	log *logger.Logger,
) *Daemon {

	ctx, cancel := context.WithCancel(context.Background())

	return &Daemon{

		cfg: cfg,

		log: log,

		ctx: ctx,

		cancel: cancel,
	}
}

func (d *Daemon) Run() error {

	d.log.Info("initializing daemon")

	d.log.Info("daemon ready")

	<-d.ctx.Done()

	return nil
}

func (d *Daemon) Shutdown() {

	d.log.Info("shutting down daemon")

	d.cancel()

}
