package service

import (
	"errors"
	"gotaway/src/typeutil"
	"log/slog"
	"net/http"
)

type ConfigurationServiceHealthCheck struct {
	Interval typeutil.DurationSerded `toml:"interval"`
	Path string `toml:"path"`
	Expected *ConfigurationServiceHealthCheckExpected `toml:"expected"`

	service *ConfigurationService
}

func (servhc ConfigurationServiceHealthCheck) GetService() *ConfigurationService {
	return servhc.service
}

func (servhc *ConfigurationServiceHealthCheck) SetService(service *ConfigurationService) {
	if servhc.service != nil {
		slog.Error("unable to SetService on ConfigurationServiceHealthCheck - already setted")
		return
	}

	servhc.service = service
}

func (servhc ConfigurationServiceHealthCheck) DoHealthCheck() (err error) {
	if servhc.service == nil {
		panic("no ConfigurationService instance linked to ConfigurationServiceHealthCheck")
	}

	baseUrl := servhc.service.GetBaseURL()
	url := baseUrl + servhc.Path

	slog.Debug("doing health check... (sending GET request)", "url", url)

	response, err := http.Get(url)

	if err != nil {
		return err
	}

	if servhc.Expected != nil {
		return servhc.Expected.IsMatchResponse(response)
	}

	isOk := response.StatusCode < 300

	if !isOk {
		err = errors.New(response.Status)
	}

	return
}

// service.health_check.expected
type ConfigurationServiceHealthCheckExpected struct {
	StatusCode typeutil.ComparableInt `toml:"status_code"`
	ContainsHeaders map[string]string `toml:"contains_headers"` // basic eq operation
}

func (servhce ConfigurationServiceHealthCheckExpected) IsMatchResponse(response *http.Response) (err error) {
	if !servhce.StatusCode.IsMatches(response.StatusCode) {
		return errors.New(response.Status)
	}

	if len(servhce.ContainsHeaders) > 0 {
		for headerName, headerValue := range servhce.ContainsHeaders {
			actualHeaderValue := response.Header.Get(headerName)

			if actualHeaderValue != headerValue {
				errText := "header '" + headerName + "' value expected == '" + headerValue + "', received '" + actualHeaderValue + "'"
				return errors.New(errText)
			}
		}
	}

	return
}