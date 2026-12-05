// Package e2e runs the U01–U10 scenarios over HTTP against ./cmd/server,
// started on a free port with a temporary data directory.
//
// NKASHOP_SERVER=http://localhost:8080 tests a running server instead.
// NKASHOP_PROFILE picks a profile from configs/profiles.json (default kecil).
package e2e

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// repoRoot is relative to this package's directory, where go test runs.
const repoRoot = "../.."

var (
	serverURL string
	profile   string

	// workDir holds the built binaries and every process's data and log.
	workDir string
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	profile = os.Getenv("NKASHOP_PROFILE")
	if profile == "" {
		profile = "kecil"
	}

	var err error
	if workDir, err = os.MkdirTemp("", "nkashop-e2e-*"); err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)
		return 1
	}
	defer os.RemoveAll(workDir)

	if url := os.Getenv("NKASHOP_SERVER"); url != "" {
		serverURL = url
		return m.Run()
	}

	srv, err := startServer(filepath.Join(workDir, "server-shared"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)
		return 1
	}
	defer srv.stop()
	serverURL = srv.url
	return m.Run()
}

type process struct {
	url     string
	cmd     *exec.Cmd
	log     *os.File
	stopped bool
}

// startServer keeps its accounts in dataDir, so a second call with the same
// directory is a restart.
func startServer(dataDir string) (*process, error) {
	return launch("server", dataDir+".log", func(addr string) []string {
		return []string{
			"-addr", addr,
			"-data", dataDir,
			"-catalog", filepath.Join(repoRoot, "data", "catalog.json"),
		}
	}, "/catalog")
}

// startClient keeps the device's key files in keysDir.
func startClient(server, keysDir string) (*process, error) {
	return launch("client", keysDir+".log", func(addr string) []string {
		return []string{
			"-addr", addr,
			"-server", server,
			"-keys", keysDir,
			"-profiles", filepath.Join(repoRoot, "configs", "profiles.json"),
			"-profile", profile,
			"-web", workDir, // no GUI needed; any existing directory will do
		}
	}, "/api/accounts")
}

func launch(name, logPath string, args func(addr string) []string, readyPath string) (*process, error) {
	bin, err := build(name)
	if err != nil {
		return nil, err
	}
	addr, err := freeAddr()
	if err != nil {
		return nil, err
	}
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return nil, err
	}
	p := &process{url: "http://" + addr, cmd: exec.Command(bin, args(addr)...), log: logFile}
	p.cmd.Stdout, p.cmd.Stderr = logFile, logFile
	if err := p.cmd.Start(); err != nil {
		logFile.Close()
		return nil, err
	}

	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(p.url + readyPath)
		if err == nil {
			resp.Body.Close()
			return p, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	p.stop()
	out, _ := os.ReadFile(logPath)
	return nil, fmt.Errorf("%s tidak menjawab di %s\n%s", name, p.url, out)
}

// stop is safe to call twice: a test stops a process to restart it, and
// t.Cleanup stops it again.
func (p *process) stop() {
	if p.stopped {
		return
	}
	p.stopped = true
	p.cmd.Process.Kill()
	p.cmd.Wait()
	p.log.Close()
}

// serverFor starts a server that stops when the test ends.
func serverFor(t *testing.T, dataDir string) *process {
	t.Helper()
	p, err := startServer(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.stop)
	return p
}

// clientFor starts a local client service that stops when the test ends.
func clientFor(t *testing.T, server, keysDir string) *process {
	t.Helper()
	p, err := startClient(server, keysDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.stop)
	return p
}

var built = map[string]string{}

// build compiles ./cmd/<name> once per test run.
func build(name string) (string, error) {
	if bin, ok := built[name]; ok {
		return bin, nil
	}
	bin := filepath.Join(workDir, name)
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/"+name)
	cmd.Dir = repoRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("build %s: %v\n%s", name, err, out)
	}
	built[name] = bin
	return bin, nil
}

func freeAddr() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	return l.Addr().String(), nil
}
