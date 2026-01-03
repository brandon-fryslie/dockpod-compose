# Services: Lifecycle Configuration

Service startup, shutdown, and health management.

## depends_on

Expresses startup and shutdown dependencies between services.

### Short syntax

```yaml
services:
  web:
    depends_on:
      - db
      - redis
  db:
    image: postgres
  redis:
    image: redis
```

### Long syntax

```yaml
services:
  web:
    depends_on:
      db:
        condition: service_healthy
        restart: true           # Restart web when db updates
      redis:
        condition: service_started
      migrations:
        condition: service_completed_successfully
        required: false         # Only warn if not available
```

Conditions:
- `service_started`: Default, service has started
- `service_healthy`: Service healthcheck passes
- `service_completed_successfully`: One-shot service completed

## restart

Restart policy on container termination.

```yaml
restart: "no"           # Never restart (default)
restart: always         # Always restart until removed
restart: on-failure     # Restart on error exit code
restart: unless-stopped # Restart unless explicitly stopped
```

## healthcheck

Health check configuration.

```yaml
healthcheck:
  test: ["CMD", "curl", "-f", "http://localhost"]
  interval: 30s
  timeout: 10s
  retries: 3
  start_period: 40s
  start_interval: 5s
```

Test formats:
```yaml
# CMD-SHELL (run via shell)
test: curl -f http://localhost || exit 1
test: ["CMD-SHELL", "curl -f http://localhost || exit 1"]

# CMD (exec directly)
test: ["CMD", "curl", "-f", "http://localhost"]

# Disable healthcheck
healthcheck:
  disable: true
```

## stop_signal

Signal sent to stop the container.

```yaml
stop_signal: SIGTERM    # default
stop_signal: SIGUSR1
```

## stop_grace_period

Time to wait before sending SIGKILL after stop signal.

```yaml
stop_grace_period: 10s   # default
stop_grace_period: 1m30s
```

## deploy

Deployment and lifecycle configuration. See `deploy.md` for full details.

```yaml
deploy:
  mode: replicated
  replicas: 3
  resources:
    limits:
      cpus: '0.5'
      memory: 512M
    reservations:
      cpus: '0.25'
      memory: 256M
  restart_policy:
    condition: on-failure
    delay: 5s
    max_attempts: 3
```

## develop

Development configuration for hot-reload. See Compose documentation.

```yaml
develop:
  watch:
    - action: sync
      path: ./src
      target: /app/src
    - action: rebuild
      path: package.json
```

## profiles

Named profiles for conditional service enablement.

```yaml
services:
  frontend:
    profiles: ["frontend"]

  debug:
    profiles:
      - debug
      - test
```

Services without `profiles` are always started. Services with `profiles` only start when that profile is active.

## post_start / pre_stop

Lifecycle hooks.

```yaml
services:
  app:
    post_start:
      - command: ./do_something.sh
        user: root
        privileged: true
        environment:
          - FOO=BAR

    pre_stop:
      - command: ./cleanup.sh
```

## attach

Control log collection.

```yaml
attach: false   # Don't collect logs until explicitly requested
```
