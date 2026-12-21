package main

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"apontador/internal/desktop"
	"apontador/internal/domain"
)

// The tray (T19) shows the timer and runs pause, resume and finish through
// the same desktop.TimerService as the frontend, so the rules and the
// timer:changed events are the same. It only translates between the menu and
// the service.

// trayIcon is the Windows app icon; it carries the small sizes the tray uses.
//
//go:embed build/windows/icon.ico
var trayIcon []byte

// trayRefreshInterval keeps the minutes in the tooltip current while running.
const trayRefreshInterval = time.Minute

// trayService is the part of desktop.TimerService the tray uses.
type trayService interface {
	Pause() (desktop.ActiveTimer, error)
	Resume() (desktop.ActiveTimer, error)
	Finish() (desktop.ActiveTimer, error)
	Active() (desktop.ActiveTimer, error)
}

type tray struct {
	svc    trayService
	log    *slog.Logger
	icon   *application.SystemTray
	menu   *application.Menu
	status *application.MenuItem
	toggle *application.MenuItem // "Pausar" or "Retomar"
	finish *application.MenuItem

	// state is the timer on display. It is only read and written on the main
	// thread (see show), which also serializes the updates.
	state desktop.ActiveTimer
}

// startTray creates the tray icon and its menu, follows timer:changed and
// refreshes the tooltip every minute until ctx is done.
func startTray(ctx context.Context, app *application.App, svc trayService, log *slog.Logger) {
	t := &tray{svc: svc, log: log}

	t.menu = app.NewMenu()
	t.status = t.menu.Add(trayText(t.state)).SetEnabled(false)
	t.menu.AddSeparator()
	t.toggle = t.menu.Add("Pausar").SetEnabled(false).OnClick(func(*application.Context) { t.toggleRunning() })
	t.finish = t.menu.Add("Finalizar").SetEnabled(false).OnClick(func(*application.Context) { t.run("finish", svc.Finish) })
	t.menu.AddSeparator()
	t.menu.Add("Abrir janela").OnClick(func(*application.Context) { focusMainWindow() })
	t.menu.Add("Sair").OnClick(func(*application.Context) { app.Quit() })

	// Left click opens the window; right click opens the menu (Wails default).
	t.icon = app.SystemTray.New()
	t.icon.SetIcon(trayIcon).SetMenu(t.menu).OnClick(focusMainWindow)
	t.icon.SetTooltip(trayText(t.state))

	app.Event.On(desktop.EventTimerChanged, func(e *application.CustomEvent) {
		if at, ok := e.Data.(desktop.ActiveTimer); ok {
			t.show(at)
			return
		}
		t.refresh()
	})

	// show runs on the main thread, which exists only once the app runs: the
	// first refresh waits for it in this goroutine.
	go func() {
		t.refresh()
		ticker := time.NewTicker(trayRefreshInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				t.refresh()
			}
		}
	}()
}

// refresh reads the active timer and shows it.
func (t *tray) refresh() {
	at, err := t.svc.Active()
	if err != nil {
		t.log.Error("tray: read active timer", "err", err)
		return
	}
	t.show(at)
}

// show puts the timer in the tooltip and in the menu.
func (t *tray) show(at desktop.ActiveTimer) {
	application.InvokeSync(func() {
		t.state = at
		text := trayText(at)
		t.icon.SetTooltip(text)
		t.status.SetLabel(text)
		if at.Status == trayPaused {
			t.toggle.SetLabel("Retomar")
		} else {
			t.toggle.SetLabel("Pausar")
		}
		t.toggle.SetEnabled(at.Active)
		t.finish.SetEnabled(at.Active)
		t.menu.Update()
	})
}

// toggleRunning pauses a running timer or resumes a paused one, as the menu
// item shows.
func (t *tray) toggleRunning() {
	shown := application.InvokeSyncWithResult(func() desktop.ActiveTimer { return t.state })
	if shown.Status == trayPaused {
		t.run("resume", t.svc.Resume)
		return
	}
	t.run("pause", t.svc.Pause)
}

// run calls a command. On success timer:changed updates the tray; on failure
// (e.g. the timer changed since the menu was drawn) the tray reads the state
// again.
func (t *tray) run(name string, command func() (desktop.ActiveTimer, error)) {
	if _, err := command(); err != nil {
		t.log.Warn("tray command failed", "command", name, "err", err)
		t.refresh()
	}
}

// Statuses of desktop.ActiveTimer the tray tells apart.
const (
	trayRunning = string(domain.StatusRunning)
	trayPaused  = string(domain.StatusPaused)
)

// trayText is the tooltip and the menu status line:
// "Gnomon: PROJ-1 01:02 (rodando)", "Gnomon: PROJ-1 (pausado)" or
// "Gnomon: sem timer".
func trayText(at desktop.ActiveTimer) string {
	switch {
	case at.Active && at.Status == trayRunning:
		return fmt.Sprintf("Gnomon: %s %s (rodando)", at.CardKey, hoursMinutes(at.ElapsedSeconds))
	case at.Active && at.Status == trayPaused:
		return fmt.Sprintf("Gnomon: %s (pausado)", at.CardKey)
	default:
		return "Gnomon: sem timer"
	}
}

// hoursMinutes formats seconds as HH:MM, rounding down to the minute.
func hoursMinutes(seconds int64) string {
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%02d:%02d", seconds/3600, seconds%3600/60)
}

// hideOnClose keeps the app in the tray when the window is closed (RN-11):
// the window is only hidden, and "Sair" in the tray menu quits the app.
// app.Quit does not go through this hook.
func hideOnClose(w *application.WebviewWindow) {
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		w.Hide()
		e.Cancel()
	})
}
