package main

import (
	"gotaway/src/config"
	"gotaway/src/config/service"
	"log/slog"
	"strconv"
	"time"
)

func getHealthCheckingServices(config *config.Configuration) (list []*service.ConfigurationService) {
	for _, service := range config.Services {
		if service.HealthCheck != nil {
			list = append(list, &service)
		}
	}

	return
}

func startHealthChecking(url string, healthCheck *service.ConfigurationServiceHealthCheck, stopChan chan bool) {
	slog.Debug("initializing health checking goroutine", "url", url)

	ticker := time.NewTicker(time.Duration(healthCheck.Interval.Duration))
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := healthCheck.DoHealthCheck(); err != nil {
				slog.Error("health check failed", "url", url, "error", err)
			}
		case <-stopChan:
			slog.Debug("stopping health checking goroutine", "url", url)
			return
		}
	}
}

func InitializeHealthCheck(config config.Configuration, closeEventChan chan bool) {
	services := getHealthCheckingServices(&config)

	if len(services) == 0 {
		slog.Debug("no services specified to health check")
		return
	}

	hcCloseChan := make(chan bool, len(services))

	slog.Debug("found " + strconv.Itoa(len(services)) + " services to health check on")

	for _, service := range services {
		go startHealthChecking(service.GetBaseURL() + service.HealthCheck.Path, service.HealthCheck, hcCloseChan)
	}

	for shouldClose := range closeEventChan {
		if shouldClose {
			slog.Debug("todo closing HealthCheck")

			// closing gorutines
			for range len(services) {
				hcCloseChan <- true
			}

			return
		}
	}
}