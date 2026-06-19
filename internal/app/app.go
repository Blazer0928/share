package app

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/Blazer0928/share/internal/config"
	"github.com/Blazer0928/share/internal/daemon"
	"github.com/Blazer0928/share/internal/logger"
)

type App struct {
	cfg *config.Config

	log *logger.Logger

	daemon *daemon.Daemon
}

func New() (*App, error) {

	cfg := config.New()

	log := logger.New()

	d := daemon.New(cfg, log)

	return &App{

		cfg: cfg,

		log: log,

		daemon: d,
	}, nil
}

func (a *App) Run() error {

	a.log.Info("starting share daemon")

	go a.waitForShutdown()

	return a.daemon.Run()
}

func (a *App) waitForShutdown() {

	ch := make(chan os.Signal, 1)

	signal.Notify(

		ch,

		syscall.SIGTERM,

		syscall.SIGINT,
	)

	<-ch

	a.daemon.Shutdown()
}
