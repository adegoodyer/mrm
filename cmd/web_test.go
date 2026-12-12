package cmd

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/adegoodyer/mrm/internal/gittest"
)

// 3.8: --web serves the UI and opens the browser on it, with -f and -t as
// the Overview's filter; the old mrm web still works.
func TestWebFlag(t *testing.T) {
	f := gittest.New(t)
	f.Clone("app")
	for _, c := range []struct {
		name, wantQuery string
		args            []string
	}{
		{"flag", "", []string{"--web"}},
		{"flag with filter", "is:clean -tag:old age:>1d tag:go", []string{"--web", "-f", "is:clean -tag:old age:>1d", "-t", "go"}},
		{"deprecated command", "", []string{"web", "--open"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			opened := filepath.Join(dir, "opened")
			script := filepath.Join(dir, "browser.sh")
			gittest.WriteFile(t, script, "printf %s \"$1\" > '"+opened+".tmp' && mv '"+opened+".tmp' '"+opened+"'\n")
			cfg := filepath.Join(dir, "config.yaml")
			gittest.WriteFile(t, cfg, "browser_cmd: sh "+script+"\nworkspaces:\n  test:\n    roots: ["+filepath.Join(f.Root, "repos")+"]\n")
			port := freePort(t)

			// The server runs until Ctrl+C, so visit it and press that from here.
			visited := make(chan error, 1)
			go func() {
				visited <- visit(opened, port, c.wantQuery)
				syscall.Kill(os.Getpid(), syscall.SIGINT)
			}()
			out, code := run(t, append(c.args, "--port", strconv.Itoa(port), "-c", cfg)...)
			select {
			case err := <-visited:
				if err != nil {
					t.Fatal(err)
				}
			default:
				t.Fatalf("stopped before the browser visited it: exit %d: %q", code, out)
			}
			if code != 0 || !strings.Contains(out, fmt.Sprintf("http://127.0.0.1:%d/?token=", port)) {
				t.Fatalf("exit %d: %q", code, out)
			}
		})
	}
}

// visit waits for the browser to be given an address, checks it and loads it.
func visit(opened string, port int, wantQuery string) error {
	var addr []byte
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		var err error
		if addr, err = os.ReadFile(opened); err == nil {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the browser was never opened")
		}
	}
	u, err := url.Parse(string(addr))
	if err != nil {
		return err
	}
	if u.Port() != strconv.Itoa(port) || u.Query().Get("login") == "" || u.Query().Get("q") != wantQuery {
		return fmt.Errorf("opened %s, want port %d, a login code and filter %q", addr, port, wantQuery)
	}
	// The opener's arguments are visible to every user on the machine.
	if u.Query().Has("token") {
		return fmt.Errorf("opened %s: the session token is on the opener's command line", addr)
	}
	jar, _ := cookiejar.New(nil)
	resp, err := (&http.Client{Jar: jar, Timeout: 10 * time.Second}).Get(string(addr))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), `id="q"`) {
		return fmt.Errorf("GET %s: %d", addr, resp.StatusCode)
	}
	if got := resp.Request.URL.Query().Get("q"); got != wantQuery {
		return fmt.Errorf("the filter after the login redirect is %q, want %q", got, wantQuery)
	}
	return nil
}

func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestWebFlagErrors(t *testing.T) {
	f := gittest.New(t)
	f.Clone("app")
	cfg := writeConfig(t, filepath.Join(f.Root, "repos"))
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	busyPort := strconv.Itoa(busy.Addr().(*net.TCPAddr).Port)

	for _, c := range []struct {
		want string
		args []string
	}{
		{"unknown flag: --web", []string{"status", "--web"}},
		{"--port needs --web", []string{"--port", "7421"}},
		{"no --json output", []string{"--web", "--json"}},
		{"missing value after is:", []string{"--web", "-f", "is:"}},
		{"may already be running", []string{"--web", "--port", busyPort}},
	} {
		if _, err := execute(append(c.args, "-c", cfg)...); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: %v, want %q", c.args, err, c.want)
		}
	}
}
