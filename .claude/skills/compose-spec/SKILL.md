# Compose Specification Skill

> Reference implementation guide for building a docker-compose compatible tool for Podman.

## Quick Reference

### Top-Level Elements

```yaml
name: myproject          # Project name (optional, defaults to directory name)
services: {}             # REQUIRED - Container definitions
networks: {}             # Network definitions
volumes: {}              # Named volume definitions
configs: {}              # Configuration data
secrets: {}              # Sensitive data
include: []              # Include other compose files
```

### Essential Service Options

```yaml
services:
  myservice:
    image: nginx:latest              # Container image
    build: ./path                    # Build from Dockerfile
    container_name: custom-name      # Explicit container name
    command: ["cmd", "arg"]          # Override CMD
    entrypoint: ["/entrypoint.sh"]   # Override ENTRYPOINT

    # Environment
    environment:
      FOO: bar
      BAZ: ${VARIABLE:-default}
    env_file: .env

    # Networking
    ports:
      - "8080:80"                    # host:container
      - "127.0.0.1:8443:443"         # bind to specific IP
    expose:
      - "3000"                       # internal only
    networks:
      - frontend
      - backend
    network_mode: host               # or bridge, none, service:name

    # Storage
    volumes:
      - ./local:/container/path      # bind mount
      - named-volume:/data           # named volume
      - /host/path:/container:ro     # read-only

    # Lifecycle
    depends_on:
      - db
    depends_on:                      # with condition
      db:
        condition: service_healthy
    restart: unless-stopped          # no, always, on-failure

    # Health
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 10s

    # Resources
    deploy:
      resources:
        limits:
          cpus: '0.5'
          memory: 512M

    # Runtime
    user: "1000:1000"
    working_dir: /app
    stdin_open: true                 # -i
    tty: true                        # -t
    privileged: false
    cap_add: [SYS_PTRACE]
    cap_drop: [NET_ADMIN]
```

### Port Syntax

```yaml
ports:
  - "3000"                    # container port, random host port
  - "8080:80"                 # HOST:CONTAINER
  - "127.0.0.1:8080:80"       # IP:HOST:CONTAINER
  - "8080:80/udp"             # with protocol
  - "8080-8090:80-90"         # port range

  # Long syntax
  - target: 80
    published: 8080
    protocol: tcp
    host_ip: 127.0.0.1
```

### Volume Syntax

```yaml
volumes:
  # Short syntax
  - ./relative:/container/path
  - /absolute:/container/path
  - named-volume:/container/path
  - ./path:/container:ro           # read-only
  - ./path:/container:rw,Z         # SELinux private

  # Long syntax
  - type: bind
    source: ./host/path
    target: /container/path
    read_only: true
    bind:
      create_host_path: true

  - type: volume
    source: my-volume
    target: /container/path
    volume:
      nocopy: true

  - type: tmpfs
    target: /tmp
    tmpfs:
      size: 100m
```

### Variable Interpolation

```yaml
# Basic substitution
image: ${IMAGE_NAME}
image: ${IMAGE_NAME:-default}     # default if unset or empty
image: ${IMAGE_NAME-default}      # default only if unset
image: ${IMAGE_NAME:?error msg}   # error if unset or empty
image: ${IMAGE_NAME?error msg}    # error only if unset

# Escape dollar sign
command: "echo $$NOT_INTERPOLATED"
```

### depends_on Conditions

```yaml
depends_on:
  db:
    condition: service_started              # default
  cache:
    condition: service_healthy              # wait for healthcheck
  migrations:
    condition: service_completed_successfully  # one-shot service
```

### Common Patterns

**Web app with database:**
```yaml
services:
  web:
    image: myapp
    ports: ["8080:80"]
    depends_on:
      db:
        condition: service_healthy
    environment:
      DATABASE_URL: postgres://db:5432/mydb

  db:
    image: postgres:15
    volumes:
      - pgdata:/var/lib/postgresql/data
    environment:
      POSTGRES_PASSWORD: ${DB_PASSWORD}
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 5s
      retries: 5

volumes:
  pgdata:
```

**Service with custom network:**
```yaml
services:
  app:
    networks:
      frontend:
        aliases: [api]
      backend:
        ipv4_address: 172.20.0.10

networks:
  frontend:
  backend:
    driver: bridge
    ipam:
      config:
        - subnet: 172.20.0.0/24
```

## Reference Files

For detailed specifications, load the appropriate reference:

### Service References (Token-Efficient)

| Reference | Contents |
|-----------|----------|
| `references/services-overview.md` | Service basics, image, build, container_name |
| `references/services-runtime.md` | command, entrypoint, user, working_dir, tty, init, platform |
| `references/services-environment.md` | environment, env_file, variable interpolation |
| `references/services-networking.md` | ports, expose, networks, network_mode, dns, extra_hosts |
| `references/services-storage.md` | volumes, configs, secrets, tmpfs |
| `references/services-resources.md` | cpu_*, mem_*, blkio_config, ulimits, devices, gpus |
| `references/services-lifecycle.md` | depends_on, restart, healthcheck, deploy, profiles |
| `references/services-security.md` | cap_add, cap_drop, privileged, security_opt, cgroup |
| `references/services-metadata.md` | labels, annotations, extends, provider, pull_policy |

### Top-Level Element References

| Reference | Use When |
|-----------|----------|
| `references/schema.json` | Validating compose YAML structure |
| `references/networking.md` | Implementing networks top-level element |
| `references/storage.md` | Implementing volumes, configs, secrets top-level |
| `references/syntax.md` | Implementing interpolation, fragments, merging, include |
| `references/profiles.md` | Implementing service profiles |
| `references/build.md` | Implementing image building |
| `references/deploy.md` | Implementing deploy/orchestration (swarm mode) |

## Implementation Priority for Podman Compatibility

1. **Core Runtime** (required for basic files)
   - Service: image, command, entrypoint, environment, env_file
   - Service: ports, expose, volumes, networks
   - Service: depends_on, restart, healthcheck
   - Top-level: networks, volumes

2. **Extended Runtime** (common in production files)
   - Service: user, working_dir, stdin_open, tty
   - Service: cap_add, cap_drop, privileged, security_opt
   - Service: labels, logging, ulimits
   - Variable interpolation with defaults

3. **Composition Features**
   - include directive
   - extends
   - profiles
   - File merging

4. **Build Support**
   - build context and dockerfile
   - build args

5. **Lower Priority**
   - deploy section (swarm-specific)
   - configs/secrets (platform-dependent)

## Key Differences: Docker vs Podman

When implementing for Podman, note:
- Podman uses `podman` CLI with mostly compatible flags
- Podman pods can group containers (similar to compose services)
- Network driver names may differ
- Volume driver support varies
- No swarm mode (deploy section mostly ignored)
- Rootless mode affects some capabilities

## Spec Version Note

The `version` field is deprecated and ignored. Compose validates against the latest schema. Unknown fields generate warnings but don't fail parsing in "loose" mode.
