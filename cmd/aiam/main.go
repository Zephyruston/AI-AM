package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	aiamhttp "aiam/internal/http"

	"aiam/internal/app"
	"aiam/internal/config"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return serve()
	}
	switch args[0] {
	case "serve":
		return serve()
	case "migrate":
		return withApp(func(a *app.App) error { return nil })
	case "rebuild-projections":
		return withApp(func(a *app.App) error { return a.Store.Rebuild(contextBackground()) })
	case "verify-audit":
		return withApp(func(a *app.App) error {
			count, err := a.Store.Verify(contextBackground())
			if err != nil {
				return err
			}
			log.Printf("audit OK: %d events", count)
			return nil
		})
	case "backup":
		return backupCommand(args[1:])
	case "restore":
		return restoreCommand(args[1:])
	case "bootstrap-admin":
		return bootstrapAdminCommand(args[1:])
	case "reset-password":
		return resetPasswordCommand(args[1:])
	case "seed-demo":
		return seedDemoCommand(args[1:])
	case "help", "-h", "--help":
		printHelp()
		return nil
	default:
		printHelp()
		return nil
	}
}

func serve() error {
	application, err := app.New(config.Load())
	if err != nil {
		return err
	}
	defer application.Close()
	runCtx, runCancel := context.WithCancel(context.Background())
	defer runCancel()
	application.Scheduler.Start(runCtx)
	router := aiamhttp.NewRouter(application)
	server := &http.Server{
		Addr: application.Config.Addr, Handler: router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	go func() {
		log.Printf("AI-AM listening on %s", application.Config.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("serve: %v", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	runCancel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(ctx)
}
