package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"

	"aiam/internal/app"
	"aiam/internal/config"
	"aiam/internal/eventstore"
	"aiam/internal/platform/database"
	"aiam/internal/platform/migrations"

	"golang.org/x/term"
)

func withApp(fn func(*app.App) error) error {
	application, err := app.New(config.Load())
	if err != nil {
		return err
	}
	defer application.Close()
	return fn(application)
}

func backupCommand(args []string) error {
	flags := flag.NewFlagSet("backup", flag.ContinueOnError)
	out := flags.String("out", "", "backup file path")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return fmt.Errorf("--out is required")
	}
	return withApp(func(a *app.App) error {
		if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
			return err
		}
		if err := a.Store.Backup(contextBackground(), *out); err != nil {
			return err
		}
		log.Printf("backup written to %s", *out)
		return nil
	})
}

func restoreCommand(args []string) error {
	flags := flag.NewFlagSet("restore", flag.ContinueOnError)
	file := flags.String("file", "", "backup file path")
	force := flags.Bool("force", false, "replace an existing database")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *file == "" {
		return fmt.Errorf("--file is required")
	}
	cfg := config.Load()
	if _, err := os.Stat(cfg.DBPath); err == nil && !*force {
		return fmt.Errorf("database already exists: %s (use --force to replace)", cfg.DBPath)
	}
	if err := os.MkdirAll(filepath.Dir(cfg.DBPath), 0o755); err != nil {
		return err
	}
	temp := cfg.DBPath + ".restore-tmp"
	_ = os.Remove(temp)
	if err := copyFile(*file, temp); err != nil {
		return err
	}
	if err := verifyBackupFile(temp); err != nil {
		_ = os.Remove(temp)
		return fmt.Errorf("backup verification failed: %w", err)
	}
	if *force {
		suffix := time.Now().Format("20060102-150405.000000000")
		oldPath := cfg.DBPath + ".before-restore-" + suffix
		if err := os.Rename(cfg.DBPath, oldPath); err != nil {
			_ = os.Remove(temp)
			return err
		}
		for _, extension := range []string{"-wal", "-shm"} {
			if _, err := os.Stat(cfg.DBPath + extension); err == nil {
				if err := os.Rename(cfg.DBPath+extension, oldPath+extension); err != nil {
					_ = os.Rename(oldPath, cfg.DBPath)
					_ = os.Remove(temp)
					return err
				}
			}
		}
		if err := os.Rename(temp, cfg.DBPath); err != nil {
			_ = os.Rename(oldPath, cfg.DBPath)
			return err
		}
		log.Printf("previous database preserved at %s", oldPath)
	} else if err := os.Rename(temp, cfg.DBPath); err != nil {
		return err
	}
	return withApp(func(a *app.App) error {
		if _, err := a.Store.Verify(contextBackground()); err != nil {
			return fmt.Errorf("restored audit verification failed: %w", err)
		}
		log.Printf("restored database from %s", *file)
		return nil
	})
}

func verifyBackupFile(path string) error {
	db, err := database.Open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx := contextBackground()
	if err := migrations.Run(ctx, db); err != nil {
		return err
	}
	store := eventstore.NewStore(db, app.NewProjector())
	_, err = store.Verify(ctx)
	return err
}

func copyFile(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func bootstrapAdminCommand(args []string) error {
	flags := flag.NewFlagSet("bootstrap-admin", flag.ContinueOnError)
	username := flags.String("username", "", "admin username")
	displayName := flags.String("display-name", "", "admin display name")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *username == "" || *displayName == "" {
		return fmt.Errorf("--username and --display-name are required")
	}
	password, err := readNewPassword()
	if err != nil {
		return err
	}
	return withApp(func(a *app.App) error {
		return a.Auth.BootstrapAdmin(contextBackground(), *username, *displayName, password)
	})
}

func resetPasswordCommand(args []string) error {
	flags := flag.NewFlagSet("reset-password", flag.ContinueOnError)
	username := flags.String("username", "", "username")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *username == "" {
		return fmt.Errorf("--username is required")
	}
	password, err := readNewPassword()
	if err != nil {
		return err
	}
	return withApp(func(a *app.App) error {
		return a.Auth.ResetPassword(contextBackground(), *username, password)
	})
}

func readNewPassword() (string, error) {
	fmt.Fprint(os.Stderr, "Password: ")
	first, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	fmt.Fprint(os.Stderr, "Repeat password: ")
	second, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	if string(first) != string(second) {
		return "", fmt.Errorf("passwords do not match")
	}
	return string(first), nil
}

func printHelp() {
	fmt.Println(`AI-AM commands:
  serve
  migrate
  bootstrap-admin --username <name> --display-name <name>
  reset-password --username <name>
  seed-demo [--reset | --reset-incompatible]
  rebuild-projections
  verify-audit
  backup --out <file>
  restore --file <file> [--force]`)
}

func contextBackground() context.Context {
	return context.Background()
}
