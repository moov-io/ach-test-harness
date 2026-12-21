// generated-from:2c8b760c1363b7498fda493d7748a9433b06572be6ab5f2accb18b144acc9e94 DO NOT REMOVE, DO UPDATE

package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/moov-io/ach"
	_ "github.com/moov-io/ach-test-harness"
	"github.com/moov-io/ach-test-harness/pkg/filedrive"
	"github.com/moov-io/base/admin"
	"github.com/moov-io/base/log"

	"github.com/gorilla/mux"

	ftp "goftp.io/server/v2"
)

// RunServers - Boots up all the servers and awaits till they are stopped.
func (env *Environment) RunServers(terminationListener chan error) func() {
	adminServer := bootAdminServer(terminationListener, env.Logger, env.Config.Servers.Admin)
	if adminServer != nil {
		env.serveConfig(adminServer)
		env.Router = adminServer.Subrouter("/api")
	} else {
		// The admin server did not start. The error is on terminationListener.
		env.Router = mux.NewRouter()
	}

	var shutdownFTPServer func()
	if env.Config.Servers.FTP != nil {
		ftpServer, shutdown := bootFTPServer(terminationListener, env.Logger, env.Config.Servers.FTP, env.Config.ValidateOpts, env.Config.responsePaths())
		env.FTPServer = ftpServer
		shutdownFTPServer = shutdown
	}

	return func() {
		if adminServer != nil {
			adminServer.Shutdown()
		}
		if shutdownFTPServer != nil {
			shutdownFTPServer()
		}
	}
}

func bootFTPServer(errs chan<- error, logger log.Logger, cfg *FTPConfig, validateOpts *ach.ValidateOpts, responsePaths []string) (*ftp.Server, func()) {
	// Setup data directory
	if err := createDataDirectories(errs, logger, cfg); err != nil {
		// Do not start the FTP server without its directories.
		return nil, func() {}
	}

	// Start the FTP server
	driver, err := filedrive.NewDriver(logger, validateOpts, cfg.RootPath)
	if err != nil {
		errs <- logger.Fatal().LogErrorf("problem creating FTP driver: %v", err).Err()
		return nil, func() {}
	}

	opts := &ftp.Options{
		Driver:   driver,
		Port:     cfg.Port,
		Hostname: cfg.Hostname,
		Auth: &ftp.SimpleAuth{
			Name:     cfg.Auth.Username,
			Password: cfg.Auth.Password,
		},
		Perm:         ftp.NewSimplePerm("user", "group"),
		PassivePorts: cfg.PassivePorts,
		Logger:       &ftp.DiscardLogger{},
	}
	server, err := ftp.NewServer(opts)
	if err != nil {
		errs <- logger.Fatal().LogErrorf("problem creating FTP server: %v", err).Err()
		return nil, func() {}
	}

	// Create directories needed for Actions
	createResponsePaths(errs, logger, driver, responsePaths)

	go func() {
		// ListenAndServe returns ftp.ErrServerClosed after Shutdown. That is not an error.
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, ftp.ErrServerClosed) {
			errs <- logger.Fatal().LogErrorf("problem running FTP server: %v", err).Err()
		}
	}()

	shutdown := func() {
		server.Shutdown()
	}

	return server, shutdown
}

func createDataDirectories(errs chan<- error, logger log.Logger, cfg *FTPConfig) error {
	// Create the root path
	if err := os.MkdirAll(cfg.RootPath, 0777); err != nil {
		err = fmt.Errorf("problem creating root directory '%s': %w", cfg.RootPath, err)
		errs <- logger.Fatal().LogErrorf("%v", err).Err()
		return err
	}

	// Create sub-paths
	path := filepath.Join(cfg.RootPath, cfg.Paths.Files)
	logger.Info().Logf("creating %s", path)
	if err := os.MkdirAll(path, 0777); err != nil {
		err = fmt.Errorf("problem creating files directory: %w", err)
		errs <- logger.Fatal().LogErrorf("%v", err).Err()
		return err
	}

	path = filepath.Join(cfg.RootPath, cfg.Paths.Return)
	logger.Info().Logf("creating %s", path)
	if err := os.MkdirAll(path, 0777); err != nil {
		err = fmt.Errorf("problem creating return directory: %w", err)
		errs <- logger.Fatal().LogErrorf("%v", err).Err()
		return err
	}

	// MkdirAll succeeds when a directory exists but is not writable, for
	// example a read-only mount or a directory with a different owner.
	// Check that the harness can write files in each directory.
	for _, dir := range []string{filepath.Join(cfg.RootPath, cfg.Paths.Files), path} {
		if err := checkWritable(logger, dir); err != nil {
			err = fmt.Errorf("directory '%s' is not writable: %w", dir, err)
			errs <- logger.Fatal().LogErrorf("%v", err).Err()
			return err
		}
	}

	return nil
}

// checkWritable writes and removes a temporary file in dir.
func checkWritable(logger log.Logger, dir string) error {
	f, err := os.CreateTemp(dir, ".write-check-*")
	if err != nil {
		return err
	}
	name := f.Name()
	err = f.Close()
	// A failed remove does not mean that the directory is not writable. On
	// Windows, the remove can fail while the file is locked. Log the failure.
	if rmErr := os.Remove(name); rmErr != nil {
		logger.Warn().Logf("problem removing write check file '%s': %v", name, rmErr)
	}
	return err
}

func createResponsePaths(errs chan<- error, logger log.Logger, driver ftp.Driver, paths []string) {
	for i := range paths {
		logger.Info().Logf("creating %s", paths[i])
		if err := driver.MakeDir(nil, paths[i]); err != nil {
			logger.Warn().Logf("problem creating %s: %v", paths[i], err)
		}
	}
}

func bootAdminServer(errs chan<- error, logger log.Logger, config HTTPConfig) *admin.Server {
	adminServer, err := admin.New(admin.Opts{
		Addr:  config.Bind.Address,
		Pprof: config.Pprof,
	})
	if err != nil {
		errs <- logger.Fatal().LogErrorf("problem creating admin server: %v", err).Err()
		return nil
	}

	go func() {
		logger.Info().Log(fmt.Sprintf("listening on %s", adminServer.BindAddr()))
		// Listen returns http.ErrServerClosed after Shutdown. That is not an error.
		if err := adminServer.Listen(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errs <- logger.Fatal().LogErrorf("problem starting admin http: %w", err).Err()
		}
	}()

	return adminServer
}

func (env *Environment) serveConfig(svc *admin.Server) {
	svc.AddHandler("/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(env.Config)
	})
}
