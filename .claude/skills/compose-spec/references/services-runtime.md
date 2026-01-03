# Services: Runtime Configuration

Runtime options for service containers.

## command

Overrides the default command declared by the container image (Dockerfile's `CMD`).

```yaml
# String form
command: bundle exec thin -p 3000

# List form (exec-style)
command: ["bundle", "exec", "thin", "-p", "3000"]

# Shell features require explicit shell
command: /bin/sh -c 'echo "hello $$HOSTNAME"'
```

Special values:
- `null`: Use default command from image
- `[]` or `''`: Override to empty (no command)

## entrypoint

Overrides the `ENTRYPOINT` instruction from the Dockerfile. If non-null, Compose ignores any default `CMD`.

```yaml
# String form
entrypoint: /code/entrypoint.sh

# List form
entrypoint:
  - php
  - -d
  - memory_limit=-1
  - vendor/bin/phpunit
```

Special values:
- `null`: Use default entrypoint from image
- `[]` or `''`: Override to empty

## user

Overrides the user used to run the container process. Default is set by image's `USER` directive, or `root`.

```yml
user: "1000:1000"
user: nginx
```

## working_dir

Overrides the container's working directory (Dockerfile's `WORKDIR`).

```yml
working_dir: /app
```

## tty

Configures service container to run with a TTY (equivalent to `docker run -t`).

```yml
tty: true
```

## stdin_open

Configures service container to run with an allocated stdin (equivalent to `docker run -i`).

```yml
stdin_open: true
```

## init

Runs an init process (PID 1) inside the container that forwards signals and reaps processes.

```yml
init: true
```

## platform

Defines the target platform for the service containers. Uses `os[/arch[/variant]]` syntax.

```yml
platform: linux/amd64
platform: linux/arm64/v8
```

## runtime

Specifies which runtime to use (e.g., `runc`, `nvidia`).

```yml
runtime: runc
```

## isolation

Specifies container isolation technology. Values are platform-specific.

```yml
isolation: hyperv
```

## hostname

Custom hostname for the service container. Must be valid RFC 1123.

```yml
hostname: myhost
```

## domainname

Custom domain name for the service container. Must be valid RFC 1123.

```yml
domainname: example.com
```

## ipc

Configures IPC isolation mode.

```yml
ipc: "shareable"
ipc: "service:[service name]"
```

## pid

Sets the PID mode for the container.

```yml
pid: "host"
```

## uts

Configures UTS namespace mode.

```yml
uts: "host"
```

## userns_mode

Sets the user namespace for the service.

```yml
userns_mode: "host"
```
