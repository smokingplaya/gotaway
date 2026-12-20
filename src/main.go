package main

import (
	"context"
	"log/slog"
	"net/http"
	"path/filepath"
	"time"

	"gotaway/src/config"
	"gotaway/src/logger"
	"gotaway/src/watcher"
)

func main() {
	slog.SetDefault(logger.New())

	configuration, err := config.LoadConfiguration()

	if err != nil {
		panic(err)
	}

	if len(configuration.Routes) == 0 {
		slog.Warn("no routes defined in the configuration file")
	}

	if len(configuration.Services) == 0 {
		slog.Warn("no services defined in the configuration file")
	}

	slog.Debug("configuration loaded successfully")

	// health check initializing
	healthCheckChan := make(chan bool, 1)

	go InitializeHealthCheck(configuration, healthCheckChan)

	mux := http.NewServeMux()
	var server http.Server = declareHttpServer(&configuration, mux)

	if configuration.General.HotReload {
		go server.ListenAndServe()

		initializeConfigWatcher(&configuration, &server)
	} else {
		server.ListenAndServe()
	}
}

func declareHttpServer(config *config.Configuration, mux http.Handler) (server http.Server) {
	return http.Server{
		Addr: config.GetBindingAddress(),
		Handler: mux,
	}
}

func reinitializeHttpServer(configuration *config.Configuration, server *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	backupMux := server.Handler
	err := server.Shutdown(ctx)

	if err != nil {
		slog.Error("failed to shutdown http server", "err", err)
		return
	}

	*server = declareHttpServer(configuration, backupMux)
}

// go: inline
func initializeConfigWatcher(configuration *config.Configuration, server *http.Server) {
	slog.Debug("initializing hot reload")

	// hot reloading
	hotReloadingChan := make(chan string, 1)

	go watcher.InitializeFileWatcher(hotReloadingChan)

	for filename := range hotReloadingChan {
		if filepath.Base(filename) != config.ConfigurationFilename {
			continue
		}

		oldBindAddress := configuration.GetBindingAddress()

		err := config.Update(configuration)

		if err != nil {
			slog.Error("an error occured while trying to update Configuration instance", "err", err)
			continue
		}

		// check for `ip_address` or `port` update
		newBindAddress := configuration.GetBindingAddress()

		// reinitialize server if ip/port have been changed 
		if oldBindAddress != newBindAddress {
			reinitializeHttpServer(configuration, server)
			go server.ListenAndServe()
			slog.Debug("http server address changed", "old_address", oldBindAddress, "new_address", newBindAddress)
		}


		slog.Debug("configuration updated")
  }
}