// Command dost runs the Dost web service: the API, the built React app
// and (in later steps) the background jobs, all in one binary.
//
// Usage:
//
//	dost                                     start the server
//	dost adduser -name N -pin 1234 -avatar 😎  create a player by hand
//
// Settings come from environment variables:
//
//	DOST_ADDR      listen address        (default 127.0.0.1:8095)
//	DOST_DB        SQLite file path      (default ./data/dost.db)
//	DOST_DRAWINGS  Scribble drawings dir (default "drawings" next to the DB)
//	DOST_VAPID_PUBLIC, DOST_VAPID_PRIVATE  push alert keys (make them with `dost vapid`)
//	DOST_AI_KEY    Gemini API key (AI refill, dost lines, theme packs); DOST_AI_MODEL overrides the model
//	DOST_BASE_URL  public site address   (default https://dost.string-wise.com)
//	DOST_DEV       "1" for local http dev: session cookie is not Secure
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata" // Asia/Kolkata day boundaries in minimal images

	"dost/internal/ai"
	"dost/internal/api"
	"dost/internal/content"
	"dost/internal/db"
	"dost/internal/jobs"
	"dost/internal/notifier"
	"dost/web"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("dost: ")

	dbPath := env("DOST_DB", "./data/dost.db")

	if len(os.Args) > 1 && os.Args[1] == "adduser" {
		if err := addUser(dbPath, os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "adduser:", err)
			os.Exit(1)
		}
		return
	}

	if len(os.Args) > 1 && os.Args[1] == "vapid" {
		// Prints a new key pair for push alerts, ready to append to .env.
		private, public, err := notifier.GenerateKeys()
		if err != nil {
			fmt.Fprintln(os.Stderr, "vapid:", err)
			os.Exit(1)
		}
		fmt.Printf("DOST_VAPID_PUBLIC=%s\nDOST_VAPID_PRIVATE=%s\n", public, private)
		return
	}

	if len(os.Args) > 1 && os.Args[1] == "cleanup" {
		// Deletes old Scribble drawings now (the weekly job does it too).
		database, err := db.Open(dbPath)
		if err == nil {
			var n int
			n, err = jobs.CleanDrawings(context.Background(), database, env("DOST_DRAWINGS", filepath.Join(filepath.Dir(dbPath), "drawings")), time.Now())
			database.Close()
			fmt.Printf("deleted %d old drawings\n", n)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "cleanup:", err)
			os.Exit(1)
		}
		return
	}

	if len(os.Args) > 1 && (os.Args[1] == "refill" || os.Args[1] == "ai-test") {
		if err := aiCommand(dbPath, os.Args[1]); err != nil {
			fmt.Fprintln(os.Stderr, os.Args[1]+":", err)
			os.Exit(1)
		}
		return
	}

	if err := serve(dbPath); err != nil {
		log.Fatal(err)
	}
}

func serve(dbPath string) error {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		return err
	}
	database, err := db.Open(dbPath)
	if err != nil {
		return err
	}
	defer database.Close()

	srv := &api.Server{
		DB:           database,
		BaseURL:      env("DOST_BASE_URL", "https://dost.string-wise.com"),
		SecureCookie: os.Getenv("DOST_DEV") != "1",
		DrawingsDir:  env("DOST_DRAWINGS", filepath.Join(filepath.Dir(dbPath), "drawings")),
	}
	gen := aiFromEnv()
	if gen != nil {
		srv.AI = gen
	} else {
		log.Printf("AI off: DOST_AI_KEY is not set; games use the saved lists")
	}
	// Push alerts are on when both VAPID keys are set (see `dost vapid`).
	var notify *notifier.Notifier
	if pub, priv := os.Getenv("DOST_VAPID_PUBLIC"), os.Getenv("DOST_VAPID_PRIVATE"); pub != "" && priv != "" {
		notify = &notifier.Notifier{
			DB:     database,
			Sender: notifier.WebPush{PublicKey: pub, PrivateKey: priv, Subject: srv.BaseURL},
			Async:  true,
		}
		srv.Notify, srv.VAPIDPublic = notify, pub
	} else {
		log.Printf("push alerts off: DOST_VAPID_PUBLIC and DOST_VAPID_PRIVATE are not set")
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", srv.Handler())
	mux.Handle("/", web.Handler())

	addr := env("DOST_ADDR", "127.0.0.1:8095")
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	jobs.Start(ctx, database, notify, gen, srv.DrawingsDir)

	errc := make(chan error, 1)
	go func() {
		log.Printf("listening on %s, database %s", addr, dbPath)
		errc <- httpSrv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		log.Print("shutting down")
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return httpSrv.Shutdown(shutCtx)
	}
	return nil
}

func addUser(dbPath string, args []string) error {
	fs := flag.NewFlagSet("adduser", flag.ContinueOnError)
	name := fs.String("name", "", "player name (2-20 characters)")
	pin := fs.String("pin", "", "4-digit PIN")
	avatar := fs.String("avatar", "", "emoji avatar (optional; initials are shown without one)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o750); err != nil {
		return err
	}
	database, err := db.Open(dbPath)
	if err != nil {
		return err
	}
	defer database.Close()

	id, err := api.CreateUser(context.Background(), database, *name, *pin, *avatar, time.Now())
	if err != nil {
		return err
	}
	fmt.Printf("created player %q with id %d\n", *name, id)
	return nil
}

// aiFromEnv returns the AI generator, or nil when no key is set.
func aiFromEnv() ai.Generator {
	key := os.Getenv("DOST_AI_KEY")
	if key == "" {
		return nil
	}
	return ai.Gemini{Key: key, Model: os.Getenv("DOST_AI_MODEL")}
}

// aiCommand runs `dost ai-test` (one small request, shows a few items)
// or `dost refill` (the hourly AI job, once).
func aiCommand(dbPath, cmd string) error {
	gen := aiFromEnv()
	if gen == nil {
		return fmt.Errorf("DOST_AI_KEY is not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if cmd == "ai-test" {
		spec, _ := content.SpecFor("scribble", "")
		items, err := content.AskItems(ctx, gen, spec, 5, "", nil)
		if err != nil {
			return err
		}
		good := content.CheckItems(spec, items, map[string]bool{})
		fmt.Printf("AI works: %d items, %d passed checks\n", len(items), len(good))
		for _, it := range good {
			fmt.Println(" -", it.Text)
		}
		return nil
	}
	database, err := db.Open(dbPath)
	if err != nil {
		return err
	}
	defer database.Close()
	return jobs.AIContent(ctx, database, gen, time.Now())
}
