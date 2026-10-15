package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	zlog "github.com/rs/zerolog/log"

	"github.com/cloud-in-a-bottle/bottled-bridge-core/bridge"
	"github.com/cloud-in-a-bottle/bottled-bridge-core/config"
	"github.com/cloud-in-a-bottle/bottled-bridge-core/events"
	"github.com/cloud-in-a-bottle/bottled-bridge-core/files"
	"github.com/cloud-in-a-bottle/bottled-bridge-core/store"
	"github.com/cloud-in-a-bottle/bottled-bridge-core/web"

	"github.com/cloud-in-a-bottle/bottled-instagram/internal/instagram"
	"github.com/cloud-in-a-bottle/bottled-instagram/internal/static"
)

const listenAddr = ":8080"

func main() {
	// Info, not the zerolog default of everything: debug and trace logs include message contents and every request.
	log := zerolog.New(zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.DateTime, NoColor: true}).
		Level(zerolog.InfoLevel).With().Timestamp().Logger()
	// Anything logging through zerolog's global logger rather than the bridge's gets only errors through.
	zlog.Logger = log.Level(zerolog.ErrorLevel)
	if err := run(log); err != nil {
		log.Fatal().Err(err).Msg("Exiting")
	}
}

func run(log zerolog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()
	fs, err := files.New(cfg.AttachmentsDir())
	if err != nil {
		return err
	}
	broker := events.NewBroker()
	opts, err := instagram.Options()
	if err != nil {
		return err
	}
	svc, err := bridge.New(opts, cfg.BridgeDBPath, st, fs, broker, log)
	if err != nil {
		return err
	}
	handler, err := web.New(web.Options{
		Config: cfg, Service: svc, Store: st, Files: fs, Broker: broker, Branding: instagram.Branding, Static: static.FS,
		Log: log, Messaging: &instagram.Messaging,
	})
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	srv := &http.Server{
		Addr:    listenAddr,
		Handler: handler,
		// Ends open event streams on shutdown.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- srv.ListenAndServe()
	}()
	log.Info().Str("addr", listenAddr).Msg("Serving")
	if err = svc.Start(ctx); err != nil {
		return err
	}

	select {
	case <-ctx.Done():
	case err = <-serveErr:
		return err
	}
	log.Info().Msg("Shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = srv.Shutdown(shutdownCtx)
	svc.Stop()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
