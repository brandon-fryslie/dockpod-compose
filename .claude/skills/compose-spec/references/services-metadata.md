# Services: Metadata and Configuration

Labels, annotations, and service composition options.

## labels

Add metadata to containers.

```yaml
# Map syntax
labels:
  com.example.description: "Accounting webapp"
  com.example.department: "Finance"

# Array syntax
labels:
  - "com.example.description=Accounting webapp"
  - "com.example.department=Finance"
```

The `com.docker.compose` prefix is reserved.

## label_file

Load labels from external file(s).

```yaml
label_file: ./app.labels

label_file:
  - ./app.labels
  - ./additional.labels
```

## annotations

Container annotations.

```yaml
annotations:
  com.example.foo: bar

annotations:
  - com.example.foo=bar
```

## extends

Share common configurations across services or files.

```yaml
extends:
  file: common.yml
  service: webapp
```

- `service`: Required. The service being referenced as base.
- `file`: Optional. Path to Compose file defining the service.

Merge rules:
- Mappings: Main definition overrides referenced
- Sequences: Combined (referenced first, then main)
- Scalars: Main definition takes precedence

```yaml
# common.yml
services:
  webapp:
    image: base-image
    environment:
      TZ: utc

# docker-compose.yml
services:
  myapp:
    extends:
      file: common.yml
      service: webapp
    environment:
      PORT: 8080
```

Result: `myapp` has both `TZ=utc` and `PORT=8080`.

## provider

Delegate service lifecycle to external component.

```yaml
services:
  database:
    provider:
      type: awesomecloud
      options:
        type: mysql
        foo: bar

  app:
    image: myapp
    depends_on:
      - database
```

The `awesomecloud` binary manages `database` lifecycle. Dependent services receive environment variables prefixed with service name (e.g., `DATABASE_URL`).

## pull_policy

Image pull behavior.

```yaml
pull_policy: always          # Always pull
pull_policy: never           # Never pull, use cache
pull_policy: missing         # Pull if not cached (default)
pull_policy: build           # Build/rebuild the image
pull_policy: daily           # Check registry every 24h
pull_policy: weekly          # Check registry every 7 days
pull_policy: every_12h       # Check registry every 12 hours
```
