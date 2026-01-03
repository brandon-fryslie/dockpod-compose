# Services Overview

A service is an abstract definition of a computing resource within an application which can be scaled or replaced independently from other components. Services are backed by a set of containers, run by the platform according to replication requirements and placement constraints.

A Compose file must declare a `services` top-level element as a map whose keys are string representations of service names, and whose values are service definitions.

## Related Reference Files

For detailed service attributes, see:

| Reference | Contents |
|-----------|----------|
| `services-runtime.md` | command, entrypoint, user, working_dir, tty, stdin_open, init, platform, runtime |
| `services-environment.md` | environment, env_file |
| `services-networking.md` | ports, expose, networks, network_mode, dns, hostname, extra_hosts, links |
| `services-storage.md` | volumes, volumes_from, configs, secrets, tmpfs |
| `services-resources.md` | cpu_*, mem_*, blkio_config, ulimits, shm_size, devices, gpus |
| `services-lifecycle.md` | depends_on, restart, healthcheck, stop_signal, deploy, develop, profiles |
| `services-security.md` | cap_add, cap_drop, privileged, security_opt, cgroup, credential_spec, read_only |
| `services-metadata.md` | image, build, container_name, labels, annotations, extends, scale |

## Basic Service Definition

```yaml
services:
  myservice:
    image: nginx:latest              # Container image
    container_name: custom-name      # Explicit container name

    # Command configuration
    command: ["cmd", "arg"]          # Override CMD
    entrypoint: ["/entrypoint.sh"]   # Override ENTRYPOINT

    # Environment
    environment:
      FOO: bar
    env_file: .env

    # Networking
    ports:
      - "8080:80"
    networks:
      - frontend

    # Storage
    volumes:
      - ./local:/container/path
      - named-volume:/data

    # Lifecycle
    depends_on:
      - db
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost"]
      interval: 30s
```

## image

`image` specifies the image to start the container from, as `[<registry>/][<project>/]<image>[:<tag>|@<digest>]`.

```yml
image: redis
image: redis:5
image: redis@sha256:0ed5d5928d...
image: docker.io/library/redis
image: my_private.registry:5000/redis
```

## build

`build` specifies the build configuration for creating a container image from source. See `build.md` for details.

```yml
# Short syntax
build: ./path

# Long syntax
build:
  context: ./dir
  dockerfile: Dockerfile.dev
  args:
    buildno: 1
```

## container_name

`container_name` specifies a custom container name. Compose does not scale a service beyond one container if this is set.

```yml
container_name: my-web-container
```

## scale

`scale` specifies the default number of containers to deploy for this service.

```yml
services:
  web:
    image: nginx
    scale: 3
```
