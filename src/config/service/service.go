package service

import (
	"net"
	"strconv"
)

type ConfigurationService struct {
	ServiceName string `toml:"service_name"`
	IpAddress net.IP `toml:"ip_address"`
	Port uint16 `toml:"port"`
	IsHttps bool `toml:"is_https"`
	HealthCheck *ConfigurationServiceHealthCheck `toml:"health_check"`
}

func (service ConfigurationService) GetIP() (ip string) {
	if service.IsIPv6() {
		ip = "IPv6 is unsupported by gotaway :9"
		return
	}

	ip = service.IpAddress.To4().String()
	return
}

func (service ConfigurationService) IsIPv4() bool {
	return service.IpAddress.To4() != nil
}

func (service ConfigurationService) IsIPv6() bool {
	ip := service.IpAddress
	return ip != nil && ip.To4() == nil && ip.To16() != nil
}


func (service ConfigurationService) GetBindingAddress() (ip string) {
	if service.IsIPv6() {
		ip = "IPv6 is unsupported by gotaway :9"
		return
	}

	ip = service.IpAddress.To4().String() + ":" + strconv.Itoa(int(service.Port))
	return
}

func (service ConfigurationService) GetBaseURL() (url string) {
	var protocolPrefix string

	if service.IsHttps {
		protocolPrefix = "https://"
	} else {
		protocolPrefix = "http://"
	}

	return protocolPrefix + service.GetBindingAddress()
}