package config

import (
	"errors"
	"gotaway/src/config/service"
	"gotaway/src/typeutil"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"strconv"

	"github.com/BurntSushi/toml"
)

const ConfigurationFilename = "gotawayconf.toml"

type Configuration struct {
	General ConfigurationGeneral `toml:"general"`
	Services map[string]service.ConfigurationService `toml:"services"`
	Routes map[string]ConfigurationRoute `toml:"routes"`
}

type ConfigurationGeneral struct {
	ServiceName string `toml:"service_name"`
	ServiceDomainName string `toml:"service_domain"`
	IpAddress net.IP `toml:"ip_address"`
	Port uint16 `toml:"port"`
	MaxConnections uint64 `toml:"max_connections"`
	HotReload bool `toml:"hot_reload"`
}

// ```go
// route = config.LookupRoute("/index.html?id=2203?utm_source=zoo.com")
// if route == nil {
//	return ctx.ResponseErr("unknown route", 404)
// }
// 
// if !route.SupportsMethod(ctx.GetMethod()) {
//	return ctx.ResponseErr("method not supported", 405)
// }
// ```
func (c Configuration) LookupRoute(path string) (foundRoute ConfigurationRoute) {
	// todo
	return
}

type ConfigurationRoute struct {
	// we would implement custom deserialization for that field so
	// in config file it can support `5s`, `10h20ms`-like literals
	RateLimit typeutil.DurationSerded `toml:"rate-limit"`
}

func (config Configuration) GetIP() (ip string) {
	if config.IsIPv6() {
		ip = "IPv6 is unsupported by gotaway :9"
		return
	}

	ip = config.General.IpAddress.To4().String()
	return
}

//go:inline
func isConfigurationFileExists() bool {
	_, err := os.Stat(ConfigurationFilename)
	return err == nil || !os.IsNotExist(err)
}

//go:inline
func applyDefaultSettings(config *Configuration) (err error) {
	def_ipv4 := net.IPv4(0, 0, 0, 0)

	config.General.IpAddress = def_ipv4
	config.General.Port = 8080
	config.General.ServiceName = "Gotaway Default"
	config.General.MaxConnections = 10_000
	config.General.HotReload = true

	return
}

// serializes config into raw bytes and writes it
// to the config file
func (config Configuration) Save() (err error) {
	var file *os.File

	if isConfigurationFileExists() {
		file, err = os.Open(ConfigurationFilename)
	} else {
		file, err = os.Create(ConfigurationFilename)
		applyDefaultSettings(&config)
	}

	if err != nil {
		return
	}

	defer file.Close()

	raw, err := toml.Marshal(&config)
	slog.Debug("Save()", "raw", raw, "self", config)

	if err != nil {
		return
	}

	file.Write(raw)

	slog.Debug("configuration file updated successfully")

	return
}

func (config Configuration) IsIPv4() bool {
	return config.General.IpAddress.To4() != nil
}

func (config Configuration) IsIPv6() bool {
	ip := config.General.IpAddress
	return ip != nil && ip.To4() == nil && ip.To16() != nil
}

func (config Configuration) GetBindingAddress() (ip string) {
	if config.IsIPv6() {
		ip = "IPv6 is unsupported by gotaway :9"
		return
	}

	ip = config.General.IpAddress.To4().String() + ":" + strconv.Itoa(int(config.General.Port))
	return
}

func readConfig() (config Configuration, err error) {
	raw, err := os.ReadFile(ConfigurationFilename)

	if err != nil {
		return
	}

	// nice
	err = toml.Unmarshal(raw, &config)

	if len(config.Services) > 0 {
		// HACK
		// setting ConfigurationHealthCheckExpected.*service to its parent
		for _, service := range config.Services {
			if service.HealthCheck == nil {
				continue
			}

			service.HealthCheck.SetService(&service)
		}
	}

	return
}

func createConfigDefault() (config Configuration, err error) {
	// magic
	err = config.Save()

	if err == nil {
		slog.Debug("successfully created new configuration file with default settings")
	}

	return
}

// returns ready-to-use configuration
//
// internal logic:
// - tries to load file either creates new with default settings
// - deserializes it to an `Configuration` structure
// - returns instance of `Configuration`
func LoadConfiguration() (config Configuration, err error) {
	slog.Debug("loading gotaway configuration")

	config, err = readConfig()

	if err != nil {
		switch {
		case errors.Is(err, fs.ErrNotExist): {
			config, err = createConfigDefault()
			break
		}
		default:
			return
		}
	}

	return
}

// reads current configuration file (`gotawayconf.toml`)
// and updates the current one to new values
func Update(config *Configuration) (err error) {
	newConfigInstance, err := readConfig()

	if err == nil {
		*config = newConfigInstance
	}

	return
}