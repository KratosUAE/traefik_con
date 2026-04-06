# traefik_con

CLI tool for monitoring [Traefik](https://traefik.io/) reverse proxy. Connects to the Traefik container via Docker SDK to provide log viewing, traffic analytics, and SSL certificate inspection.

## Features

- **Access logs** — tail or follow mode with filtering by IP, status code, and path
- **Top analytics** — aggregate top IPs, URLs, or status codes with optional geolocation enrichment via [ipinfo.io](https://ipinfo.io/)
- **SSL certificates** — parse `acme.json` and display certificate expiry with color-coded warnings
- **Version** — show Traefik version from the running container

## Prerequisites

- Docker running with a Traefik container
- Access to the Docker socket (`/var/run/docker.sock`)
- *(Optional)* `IPINFO_TOKEN` in `~/.aux/.env` for IP geolocation in `top` command

## Install

### From source

```bash
git clone https://github.com/KratosUAE/traefik_con.git
cd traefik_con
go build -o traefik_con .
```

### Using build script

```bash
./build.sh
```

Builds with version from git tag and installs to `~/.aux/bin/`.

## Usage

### Logs

```bash
traefik_con log              # last 50 lines
traefik_con log -n 100       # last 100 lines
traefik_con log -n 0         # follow mode (tail -f)
traefik_con log --ip 1.2.3.4 # filter by client IP
traefik_con log --status 5xx # filter by status pattern
traefik_con log --path /api  # filter by path substring
```

### Top analytics

```bash
traefik_con top                    # top IPs (default)
traefik_con top --url              # top URLs
traefik_con top --status           # top status codes
traefik_con top --ip-status 404    # top IPs for specific status
traefik_con top --since 1h         # only last hour
traefik_con top -n 20             # show top 20 entries
```

Geolocation is added automatically when `IPINFO_TOKEN` is set. Results are cached in `~/.cache/traefik-con/geo.json` (7-day TTL).

### Certificates

```bash
traefik_con certs                          # show SSL cert expiry
traefik_con certs --acme-path /etc/acme.json  # custom acme.json path
```

Color coding: green (>30 days), yellow (>7 days), red (≤7 days).

### Version

```bash
traefik_con version    # show Traefik version
```

### Global flags

```bash
traefik_con --container my-traefik log   # specify container name
```

## License

MIT
