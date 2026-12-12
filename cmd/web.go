package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/adegoodyer/mrm/internal/browser"
	"github.com/adegoodyer/mrm/internal/forgeapi"
	"github.com/adegoodyer/mrm/internal/paths"
	"github.com/adegoodyer/mrm/internal/web"
)

var (
	flagWeb     bool // mrm --web
	flagWebPort int
)

const webPortUsage = "port for the web UI (default web.port in the config, 7420)"

// runWeb serves the web UI until Ctrl+C and opens the browser on it. -f and
// -t become the Overview's starting filter, as they do for the TUI.
func runWeb(ctx context.Context) error {
	if flagJSON {
		return errors.New("the web UI has no --json output: use mrm status --json")
	}
	a, err := newApp()
	if err != nil {
		return err
	}
	if _, err := query(); err != nil {
		return err
	}
	port := flagWebPort
	if port == 0 {
		port = a.cfg.Web.Port
	}
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if errors.Is(err, syscall.EADDRINUSE) {
		return fmt.Errorf("port %d is in use: the web UI may already be running - use that one, or pick another port with --port", port)
	}
	if err != nil {
		return fmt.Errorf("can't listen on 127.0.0.1:%d: %w", port, err)
	}
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	srv, err := web.New(ctx, web.Options{
		Config:     a.cfg,
		Engine:     a.eng,
		Workspaces: a.workspaces,
		Port:       port,
		Forge:      forgeapi.New(a.cfg, paths.ForgeCache()),
	})
	if err != nil {
		return err
	}
	addr := func(param, value string) string {
		a := fmt.Sprintf("http://127.0.0.1:%d/?%s=%s", port, param, value)
		if q := queryString(); q != "" {
			a += "&q=" + url.QueryEscape(q)
		}
		return a
	}
	fmt.Println("mrm web UI: " + addr("token", srv.Token()))
	fmt.Println("Ctrl+C to stop. The token is new each run; anyone with this address can sync your repos.")
	// Never the token: other users can read the opener's command line.
	if err := browser.Open(a.cfg.BrowserCmd, addr("login", srv.LoginCode())); err != nil {
		fmt.Fprintln(os.Stderr, a.style.Yellow("warning: ")+err.Error())
	}
	return srv.Serve(ln)
}
