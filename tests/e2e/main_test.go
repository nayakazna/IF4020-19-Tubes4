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
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	profile = os.Getenv("NKASHOP_PROFILE")
	if profile == "" {
		profile = "kecil"
	}

	if url := os.Getenv("NKASHOP_SERVER"); url != "" {
		serverURL = url
		return m.Run()
	}

	stop, err := startServer()
	if err != nil {
		fmt.Fprintln(os.Stderr, "e2e:", err)
		return 1
	}
	defer stop()
	return m.Run()
}

// startServer returns once the server answers GET /catalog.
func startServer() (stop func(), err error) {
	work, err := os.MkdirTemp("", "nkashop-e2e-*")
	if err != nil {
		return nil, err
	}
	cleanup := func() { os.RemoveAll(work) }

	bin := filepath.Join(work, "server")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-o", bin, "./cmd/server")
	build.Dir = repoRoot
	if out, err := build.CombinedOutput(); err != nil {
		cleanup()
		return nil, fmt.Errorf("build server: %v\n%s", err, out)
	}

	addr, err := freeAddr()
	if err != nil {
		cleanup()
		return nil, err
	}
	logFile, err := os.Create(filepath.Join(work, "server.log"))
	if err != nil {
		cleanup()
		return nil, err
	}
	cmd := exec.Command(bin,
		"-addr", addr,
		"-data", filepath.Join(work, "data"),
		"-catalog", filepath.Join(repoRoot, "data", "catalog.json"),
	)
	cmd.Stdout, cmd.Stderr = logFile, logFile
	if err := cmd.Start(); err != nil {
		logFile.Close()
		cleanup()
		return nil, err
	}
	stop = func() {
		cmd.Process.Kill()
		cmd.Wait()
		logFile.Close()
		cleanup()
	}

	serverURL = "http://" + addr
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(serverURL + "/catalog")
		if err == nil {
			resp.Body.Close()
			return stop, nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	log, _ := os.ReadFile(logFile.Name())
	stop()
	return nil, fmt.Errorf("server tidak menjawab di %s\n%s", serverURL, log)
}

func freeAddr() (string, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	defer l.Close()
	return l.Addr().String(), nil
}
