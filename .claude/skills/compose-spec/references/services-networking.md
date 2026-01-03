# Services: Networking Configuration

Network-related service options.

## ports

Exposes container ports to the host.

### Short syntax

`[HOST:]CONTAINER[/PROTOCOL]`

```yaml
ports:
  - "3000"                    # Container port, random host port
  - "8080:80"                 # HOST:CONTAINER
  - "127.0.0.1:8080:80"       # IP:HOST:CONTAINER
  - "8080:80/udp"             # With protocol
  - "8080-8090:80-90"         # Port range
  - "[::1]:6000:6000"         # IPv6
```

### Long syntax

```yaml
ports:
  - name: web
    target: 80                 # Container port
    published: "8080"          # Host port (can be range "8080-9000")
    host_ip: 127.0.0.1         # Bind to specific IP
    protocol: tcp              # tcp or udp
    app_protocol: http         # Application protocol hint
    mode: host                 # host or ingress
```

## expose

Exposes ports to linked services (not to host).

```yaml
expose:
  - "3000"
  - "8000"
  - "8080-8085/tcp"
```

## networks

Defines networks the service container connects to.

```yaml
# Simple list
networks:
  - frontend
  - backend

# With options
networks:
  frontend:
    aliases:
      - api
      - api.local
  backend:
    ipv4_address: 172.20.0.10
    ipv6_address: 2001:db8::10
    priority: 1000
```

### Network options

- `aliases`: Alternative hostnames on this network
- `ipv4_address`/`ipv6_address`: Static IP addresses
- `priority`: Connection order (higher = first)
- `mac_address`: Custom MAC address
- `driver_opts`: Driver-specific options

## network_mode

Sets the container's network mode. Cannot be used with `networks`.

```yaml
network_mode: "host"
network_mode: "none"
network_mode: "service:other_service"
network_mode: "container:other_container"
```

## dns

Custom DNS servers.

```yaml
dns: 8.8.8.8
dns:
  - 8.8.8.8
  - 9.9.9.9
```

## dns_search

Custom DNS search domains.

```yaml
dns_search: example.com
dns_search:
  - dc1.example.com
  - dc2.example.com
```

## dns_opt

Custom DNS options.

```yaml
dns_opt:
  - use-vc
  - no-tld-query
```

## extra_hosts

Adds hostname mappings to `/etc/hosts`.

```yaml
# Short syntax
extra_hosts:
  - "somehost=162.242.195.82"
  - "myhostv6=::1"

# Long syntax
extra_hosts:
  somehost: "162.242.195.82"
  otherhost: "50.31.209.229"
```

## links

Links to containers in another service.

```yaml
links:
  - db
  - db:database
  - redis
```

Links also express implicit `depends_on`.

## external_links

Links to containers outside Compose.

```yaml
external_links:
  - redis
  - database:mysql
```

## mac_address

Sets MAC address for the service container.

```yaml
mac_address: "02:42:ac:11:00:02"
```
