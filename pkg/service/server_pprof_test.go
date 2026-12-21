package service

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/moov-io/base/admin"
	"github.com/moov-io/base/log"
	"github.com/stretchr/testify/require"
)

func TestBootAdminServer_PprofExposure(t *testing.T) {
	tests := []struct {
		name   string
		pprof  *admin.Pprof
		status int
	}{
		{name: "omitted config keeps historical pprof on", pprof: nil, status: http.StatusOK},
		{name: "explicitly disabled", pprof: &admin.Pprof{Enabled: false}, status: http.StatusNotFound},
		{name: "explicitly enabled", pprof: &admin.Pprof{Enabled: true}, status: http.StatusOK},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			errs := make(chan error, 1)
			server := bootAdminServer(errs, log.NewNopLogger(), HTTPConfig{
				Bind:  BindAddress{Address: "127.0.0.1:0"},
				Pprof: tc.pprof,
			})
			require.NotNil(t, server)
			t.Cleanup(server.Shutdown)

			for _, path := range []string{"/debug/pprof/", "/debug/pprof/cmdline"} {
				require.Equal(t, tc.status, adminHTTPStatus(t, server.BindAddr(), path), path)
			}

			require.Equal(t, http.StatusOK, adminHTTPStatus(t, server.BindAddr(), "/metrics"))
			require.Empty(t, errs)
		})
	}
}

func adminHTTPStatus(t *testing.T, addr, path string) int {
	t.Helper()

	var last error
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err != nil {
			last = err
			time.Sleep(20 * time.Millisecond)
			continue
		}

		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		_, err = fmt.Fprintf(conn, "GET %s HTTP/1.0\r\nHost: localhost\r\n\r\n", path)
		if err != nil {
			conn.Close()
			last = err
			time.Sleep(20 * time.Millisecond)
			continue
		}

		line, err := bufio.NewReader(conn).ReadString('\n')
		conn.Close()
		if err != nil {
			last = err
			time.Sleep(20 * time.Millisecond)
			continue
		}

		parts := strings.SplitN(strings.TrimSpace(line), " ", 3)
		require.GreaterOrEqual(t, len(parts), 2, line)
		code, err := strconv.Atoi(parts[1])
		require.NoError(t, err, line)
		return code
	}

	require.NoError(t, last)
	return 0
}

func TestRunServers_FTPStartupFailureIsReported(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions do not stop directory creation on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("root can write to a read-only directory")
	}

	root := t.TempDir()
	require.NoError(t, os.Chmod(root, 0500))
	t.Cleanup(func() { _ = os.Chmod(root, 0700) })

	env := &Environment{
		Logger: log.NewNopLogger(),
		Config: &Config{
			Servers: ServerConfig{
				FTP: &FTPConfig{
					RootPath: filepath.Join(root, "data"),
					Hostname: "127.0.0.1",
					Port:     freeTCPPort(t),
					Paths:    Paths{Files: "/outbound/", Return: "/returned/"},
				},
				Admin: HTTPConfig{Bind: BindAddress{Address: "127.0.0.1:0"}},
			},
		},
	}

	termListener := NewTerminationListener()

	// RunServers must return even when the FTP server cannot create its directories.
	// The test does not stop the admin server. goftp.io/server/v2 has a data
	// race when Shutdown runs before Serve sets up the server, so the tests
	// leave the servers running until the test process ends.
	done := make(chan struct{})
	go func() {
		env.RunServers(termListener)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("RunServers blocked on the FTP startup error")
	}

	// The FTP server does not start without its directories.
	require.Nil(t, env.FTPServer)

	// The startup error must reach AwaitTermination, which reports it.
	result := make(chan error, 1)
	go func() { result <- AwaitTermination(env.Logger, termListener) }()
	select {
	case err := <-result:
		require.ErrorContains(t, err, "problem creating root directory")
	case <-time.After(5 * time.Second):
		t.Fatal("AwaitTermination did not get the FTP startup error")
	}
}

func TestRunServers_ExistingReadOnlyDataDirectoryIsReported(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("directory permissions do not stop writes on Windows")
	}
	if os.Getuid() == 0 {
		t.Skip("root can write to a read-only directory")
	}

	root := t.TempDir()
	for _, dir := range []string{"outbound", "returned"} {
		require.NoError(t, os.MkdirAll(filepath.Join(root, dir), 0755))
		require.NoError(t, os.Chmod(filepath.Join(root, dir), 0500))
	}
	require.NoError(t, os.Chmod(root, 0500))
	t.Cleanup(func() {
		_ = os.Chmod(root, 0700)
		for _, dir := range []string{"outbound", "returned"} {
			_ = os.Chmod(filepath.Join(root, dir), 0700)
		}
	})

	env := &Environment{
		Logger: log.NewNopLogger(),
		Config: &Config{
			Servers: ServerConfig{
				FTP: &FTPConfig{
					RootPath: root,
					Hostname: "127.0.0.1",
					Port:     freeTCPPort(t),
					Paths:    Paths{Files: "/outbound/", Return: "/returned/"},
				},
				Admin: HTTPConfig{Bind: BindAddress{Address: "127.0.0.1:0"}},
			},
		},
	}

	termListener := make(chan error, terminationBuffer)
	env.RunServers(termListener)

	require.Nil(t, env.FTPServer)
	select {
	case err := <-termListener:
		require.ErrorContains(t, err, "is not writable")
	case <-time.After(5 * time.Second):
		t.Fatal("the read-only data directory did not report a startup error")
	}

	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	require.Len(t, entries, 2, "the write check must not leave files")
}

func TestRunServers_FTPStarts(t *testing.T) {
	ftpPort := freeTCPPort(t)
	env := &Environment{
		Logger: log.NewNopLogger(),
		Config: &Config{
			Servers: ServerConfig{
				FTP: &FTPConfig{
					RootPath: t.TempDir(),
					Hostname: "127.0.0.1",
					Port:     ftpPort,
					Paths:    Paths{Files: "/outbound/", Return: "/returned/"},
				},
				Admin: HTTPConfig{Bind: BindAddress{Address: "127.0.0.1:0"}},
			},
		},
	}

	termListener := NewTerminationListener()
	// Do not stop the servers. See TestRunServers_FTPStartupFailureIsReported.
	env.RunServers(termListener)

	require.NotNil(t, env.FTPServer)

	// Wait until the FTP server accepts connections.
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(ftpPort))
	require.Eventually(t, func() bool {
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err != nil {
			return false
		}
		conn.Close()
		return true
	}, 5*time.Second, 20*time.Millisecond)
	require.Empty(t, termListener)
}

// freeTCPPort returns a TCP port on 127.0.0.1 that is free at this moment.
func freeTCPPort(t *testing.T) int {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := ln.Addr().(*net.TCPAddr).Port
	require.NoError(t, ln.Close())
	return port
}

func TestAwaitTermination_SignalReturnsNil(t *testing.T) {
	termListener := make(chan error, 1)
	termListener <- &signalError{sig: syscall.SIGTERM}

	require.NoError(t, AwaitTermination(log.NewNopLogger(), termListener))
}
