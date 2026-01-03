# Services: Storage Configuration

Volumes, configs, secrets, and tmpfs configuration for services.

## volumes

Defines mounts accessible by service containers.

### Short syntax

`VOLUME:CONTAINER_PATH[:ACCESS_MODE]`

```yaml
volumes:
  # Bind mounts
  - ./relative:/container/path
  - /absolute:/container/path
  - ./path:/container:ro            # Read-only
  - ./path:/container:rw,Z          # SELinux private

  # Named volumes
  - named-volume:/container/path
```

Access modes: `rw` (default), `ro`, `z` (SELinux shared), `Z` (SELinux private)

### Long syntax

```yaml
volumes:
  # Named volume
  - type: volume
    source: db-data
    target: /data
    read_only: false
    volume:
      nocopy: true
      subpath: sub

  # Bind mount
  - type: bind
    source: ./host/path
    target: /container/path
    read_only: true
    bind:
      propagation: rprivate
      create_host_path: true
      selinux: z

  # tmpfs
  - type: tmpfs
    target: /tmp
    tmpfs:
      size: 100m
      mode: 1777
```

Mount types: `volume`, `bind`, `tmpfs`, `image`, `npipe`, `cluster`

## volumes_from

Mounts volumes from another service or container.

```yaml
volumes_from:
  - service_name
  - service_name:ro
  - container:container_name
  - container:container_name:rw
```

## configs

Grants access to configuration data.

### Short syntax

```yaml
services:
  redis:
    configs:
      - my_config
      - my_other_config
configs:
  my_config:
    file: ./my_config.txt
  my_other_config:
    external: true
```

### Long syntax

```yaml
services:
  redis:
    configs:
      - source: my_config
        target: /redis_config
        uid: "103"
        gid: "103"
        mode: 0440
```

## secrets

Grants access to sensitive data.

### Short syntax

```yaml
services:
  frontend:
    secrets:
      - server-certificate
secrets:
  server-certificate:
    file: ./server.cert
```

### Long syntax

```yaml
services:
  frontend:
    secrets:
      - source: server-certificate
        target: /run/secrets/server.crt
        uid: "103"
        gid: "103"
        mode: 0440
secrets:
  server-certificate:
    external: true
```

## tmpfs

Mounts a temporary filesystem.

```yaml
# Simple list
tmpfs:
  - /run
  - /tmp

# With options
tmpfs:
  - /data:mode=755,uid=1009,gid=1009
  - /run
```

## storage_opt

Storage driver options.

```yaml
storage_opt:
  size: '1G'
```
