# Services: Resource Configuration

CPU, memory, and device resource limits and reservations.

## CPU Options

### cpus

Number of CPUs to allocate (fractional). `0.000` means no limit.

```yaml
cpus: '0.5'
cpus: '2'
```

### cpu_count

Number of usable CPUs for service container.

### cpu_percent

Usable percentage of available CPUs.

### cpu_shares

Relative CPU weight versus other containers (integer).

```yaml
cpu_shares: 1024
```

### cpu_period / cpu_quota

CPU CFS scheduler configuration (Linux).

### cpu_rt_runtime / cpu_rt_period

Realtime scheduler configuration.

```yaml
cpu_rt_runtime: '400ms'
cpu_rt_period: '1400us'
```

### cpuset

Explicit CPUs to allow execution on.

```yaml
cpuset: "0-3"
cpuset: "0,1"
```

## Memory Options

### mem_limit

Maximum memory a container can use.

```yaml
mem_limit: 512M
mem_limit: 1G
```

### mem_reservation

Memory reservation (soft limit).

```yaml
mem_reservation: 256M
```

### memswap_limit

Total memory + swap. Set to same as `mem_limit` to disable swap.

```yaml
memswap_limit: 1G
```

### mem_swappiness

Percentage (0-100) for swapping anonymous memory pages.

```yaml
mem_swappiness: 60
```

## Block I/O Options

### blkio_config

Block I/O limits for the service.

```yaml
blkio_config:
  weight: 300
  weight_device:
    - path: /dev/sda
      weight: 400
  device_read_bps:
    - path: /dev/sdb
      rate: '12mb'
  device_write_bps:
    - path: /dev/sdb
      rate: '1024k'
  device_read_iops:
    - path: /dev/sdb
      rate: 120
  device_write_iops:
    - path: /dev/sdb
      rate: 30
```

## Device Options

### devices

Device mappings as `HOST_PATH:CONTAINER_PATH[:CGROUP_PERMISSIONS]`.

```yaml
devices:
  - "/dev/ttyUSB0:/dev/ttyUSB0"
  - "/dev/sda:/dev/xvda:rwm"
  # CDI syntax
  - "vendor1.com/device=gpu"
```

### device_cgroup_rules

Device cgroup rules.

```yaml
device_cgroup_rules:
  - 'c 1:3 mr'
  - 'a 7:* rmw'
```

### gpus

GPU device allocation.

```yaml
gpus: all

gpus:
  - driver: nvidia
    count: 2
```

## Other Limits

### ulimits

Override default ulimits.

```yaml
ulimits:
  nproc: 65535
  nofile:
    soft: 20000
    hard: 40000
```

### shm_size

Size of `/dev/shm`.

```yaml
shm_size: '2gb'
shm_size: 10000000
```

### pids_limit

Container PIDs limit (-1 for unlimited).

```yaml
pids_limit: 100
```

### oom_kill_disable

Prevent OOM killer from killing this container.

```yaml
oom_kill_disable: true
```

### oom_score_adj

OOM killer preference (-1000 to 1000).

```yaml
oom_score_adj: -500
```
