# gotaway
Gotaway (Go API Gateway) is a minimalist [API gateway](https://en.wikipedia.org/wiki/API_management#Gateway) written entirely in [Go](https://go.dev) over standart [http](https://pkg.go.dev/net/http) library, with flexible configuration through [TOML](https://toml.io).

## Features
- Lightweight
- Disableable config Hot Reload
- Services health check
- Quite simple configuration
- As fast as Go itself

## Configuration
All configuration (including routes) is defined in `gotawayconf.toml`, which is a obviously [TOML](toml.io) document.

### `general` section
`general` section contains shared settings, including IP addresses and ports to bind HTTP server on, and such things.

```toml
[general]
  service_name = "Gotaway Default"
  listen_ipv4 = "0.0.0.0"
  listen_port = 8080
  max_connections = 10000
```
<figcaption>Default configuration</figcaption>

### `servers` section
`servers` section contains declaration of servers that gotaway would be interacting with

```toml
[services]
# shared settings

[services.id]
service_name = "Gotaway ID"
ip_address = "22.52.55.9"
port = 40
```

#### `service.health_check` section

### `routes` section & routes declaring
`routes` section contains, well, routes yeah.

```toml
[routes]
# shared settings for all routes

rate-limit = 60 # 60req per 1 minute
# rate-limit through time.Duration is sooo freaking funny omgg YO swag LMAO idk HYPE HYPE 3D

[routes="/404"]
path = "{currentWorkingDirectory}/templates/404baked.html" # convy, isn't it?
rate-limit = 0

[routes="/signin"]
service = "id"
path = "/frontend/signin?utm_source={currentRequest.query.utm_source}" # /frontend/signin endpoint of "id" service
rate-limit = 0
```

## Building
### `Debug` mode
```
go build -o gotaway-release -tags debug ./src
```

### Release mode
```
go build -o gotaway-release ./src
```

### Run in `debug` mode
```
go run -tags debug ./src
```

---
<!-- ALWAYS should be in the end of the file -->
<div align="center">
  <img src="./.github/assets/authors.png" width="90%"/>
</div>