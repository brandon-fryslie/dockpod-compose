# Services: Security Configuration

Security and isolation settings for service containers.

## cap_add / cap_drop

Add or drop Linux capabilities.

```yaml
cap_add:
  - ALL
  - SYS_PTRACE
  - NET_ADMIN

cap_drop:
  - NET_ADMIN
  - SYS_ADMIN
```

Common capabilities:
- `NET_ADMIN`: Network configuration
- `SYS_PTRACE`: Process tracing
- `SYS_ADMIN`: System administration
- `SETUID`/`SETGID`: User/group ID changes
- `ALL`: All capabilities

## privileged

Run container with elevated privileges.

```yaml
privileged: true
```

## security_opt

Override default labeling scheme.

```yaml
security_opt:
  - label:user:USER
  - label:role:ROLE
  - no-new-privileges:true
  - seccomp:unconfined
  - apparmor:unconfined
```

## read_only

Create container with read-only root filesystem.

```yaml
read_only: true
```

## cgroup

Cgroup namespace to join.

```yaml
cgroup: host     # Use host's cgroup namespace
cgroup: private  # Use own private cgroup namespace
```

## cgroup_parent

Parent cgroup for the container.

```yaml
cgroup_parent: m-executor-abcd
```

## credential_spec

Credential spec for managed service accounts (Windows).

```yaml
credential_spec:
  file: my-credential-spec.json

credential_spec:
  registry: my-credential-spec

# With gMSA config
credential_spec:
  config: my_credential_spec
```

## group_add

Additional groups for the user inside the container.

```yaml
group_add:
  - mail
  - video
```

## sysctls

Kernel parameters to set in the container.

```yaml
# Map syntax
sysctls:
  net.core.somaxconn: 1024
  net.ipv4.tcp_syncookies: 0

# Array syntax
sysctls:
  - net.core.somaxconn=1024
  - net.ipv4.tcp_syncookies=0
```

Only namespaced sysctls are supported.
