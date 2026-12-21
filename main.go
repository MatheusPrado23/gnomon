// Command gnomon composes the desktop app: database, timer use cases,
// Wails services and events, and the idle monitor (docs/arquitetura.md §3,
// §7.3). It holds no business rules.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"apontador/internal/clock"
	"apontador/internal/desktop"
	"apontador/internal/idle"
	"apontador/internal/storage"
	"apontador/internal/tracker"
)

// Frontend build output embedded into the binary.
//
//go:embed all:frontend/dist
var assets embed.FS

const (
	// singleInstanceID identifies the app for the single-instance lock. It
	// keeps the ID from before the rename to Gnomon: a Gnomon started while
	// an old Apontador runs is then a second instance and only brings the
	// Apontador window forward, instead of opening the same data at once
	// (docs/tarefas/T31).
	singleInstanceID = "dev.apontador.app"
	// mainWindowName is the internal name of the only window.
	mainWindowName = "main"
	logFileName    = desktop.LogFileName
)

// Size of the main window in DIP. Wails counts the outer size: the title bar
// (~31 px) and the borders (~8 px) come out of it. At 480×840 the Timer tab
// fits whole with a running timer and three latest timers; the minimum still
// shows the timer card, and below the room the latest timers need, only that
// list scrolls (docs/tarefas/T29).
const (
	windowWidth     = 480
	windowHeight    = 840
	windowMinWidth  = 420
	windowMinHeight = 640
)

func init() {
	// Typed events: the binding generator emits their TypeScript types and
	// Wails checks each payload against the registered type.
	application.RegisterEvent[desktop.ActiveTimer](desktop.EventTimerChanged)
	application.RegisterEvent[desktop.IdlePausedEvent](desktop.EventIdlePaused)
}

func main() {
	// The data of the old Apontador moves to the Gnomon folder before the log
	// opens, since opening it creates the folder. If the old folder cannot
	// move, this run keeps using it and the next start tries again.
	dbPath, prepareErr := desktop.PrepareDatabasePath(os.Getenv, os.UserConfigDir, os.Rename)
	if prepareErr != nil && !errors.Is(prepareErr, desktop.ErrLegacyDataNotMoved) {
		log.Fatalf("prepare database path: %v", prepareErr)
	}
	logFile, err := openLogFile(filepath.Dir(dbPath))
	if err != nil {
		log.Fatalf("open log: %v", err)
	}
	logger := slog.New(slog.NewTextHandler(logFile, nil))
	if prepareErr != nil {
		logger.Warn("data folder kept under the old name", "path", dbPath, "err", prepareErr)
	}

	err = run(dbPath, logger)
	if err != nil {
		logger.Error("app stopped", "err", err)
	}
	_ = logFile.Close()
	if err != nil {
		os.Exit(1)
	}
}

// openLogFile opens (or creates) the log file in dir for appending.
func openLogFile(dir string) (*os.File, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create directory: %w", err)
	}
	return os.OpenFile(filepath.Join(dir, logFileName), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
}

func run(dbPath string, logger *slog.Logger) error {
	// The app is created before the database is opened: application.New takes
	// the single-instance lock, and a second instance exits inside it without
	// touching the database (it would otherwise run Recover on the first
	// instance's running timer).
	app := application.New(application.Options{
		Name:        "Gnomon",
		Description: "Cronômetro de tempo para cards do Jira",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID:               singleInstanceID,
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { focusMainWindow() },
		},
		// Wails errors (e.g. an event payload that does not match its
		// registered type) go to the app log: a GUI build has no console.
		ErrorHandler: func(err error) { logger.Error("wails", "err", err) },
	})

	ctx := context.Background()
	store, err := storage.Open(ctx, dbPath)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}

	svc := tracker.NewService(store, clock.Real{}, desktop.NewNotifier(wailsEmitter{app: app}))
	if err := svc.Recover(ctx); err != nil {
		logger.Error("recover timer", "err", err)
	}

	timerService := desktop.NewTimerService(svc, time.Local, clock.Real{}, logger)
	app.RegisterService(application.NewService(timerService))

	monitor := idle.NewMonitor(
		idle.NewSystemDetector(), clock.Real{}, desktop.NewIdleBridge(svc, logger), idle.DefaultConfig(),
	)
	monitorCtx, stopMonitor := context.WithCancel(ctx)
	monitorDone := make(chan struct{})
	go func() {
		defer close(monitorDone)
		monitor.Run(monitorCtx)
	}()

	trayCtx, stopTray := context.WithCancel(ctx)
	startTray(trayCtx, app, timerService, logger)

	var shutdownOnce sync.Once
	shutdown := func() {
		shutdownOnce.Do(func() {
			stopTray()
			stopMonitor()
			<-monitorDone // no heartbeat or idle pause may race the final pause
			if err := svc.Shutdown(context.Background()); err != nil {
				logger.Error("pause timer on shutdown", "err", err)
			}
			if err := store.Close(); err != nil {
				logger.Error("close database", "err", err)
			}
		})
	}
	// "Sair" in the tray calls app.Quit, which runs the OnShutdown hooks. Run
	// can also end without them (e.g. the Windows session ends): shutdown
	// runs once Run returns as well.
	app.OnShutdown(shutdown)

	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      mainWindowName,
		Title:     "Gnomon",
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  windowMinWidth,
		MinHeight: windowMinHeight,
		URL:       "/",
	})
	hideOnClose(window)

	runErr := app.Run()
	shutdown()
	return runErr
}

// focusMainWindow brings the existing window forward when a second instance
// is launched. Windows refuses focus to a background process (the taskbar
// button only flashes), so the window is briefly made topmost: that raises it
// above the others even when Focus is refused.
func focusMainWindow() {
	w, ok := application.Get().Window.GetByName(mainWindowName)
	if !ok {
		return
	}
	w.UnMinimise()
	w.Show()
	w.SetAlwaysOnTop(true)
	w.SetAlwaysOnTop(false)
	w.Focus()
}

// wailsEmitter adapts the Wails event API to desktop.EventEmitter.
type wailsEmitter struct {
	app *application.App
}

func (e wailsEmitter) Emit(name string, data any) {
	e.app.Event.Emit(name, data)
}
