# Services: Environment Configuration

Environment variables and env file configuration for services.

## environment

Defines environment variables set in the container. Can use array or map syntax.

```yaml
# Map syntax
environment:
  RACK_ENV: development
  SHOW: "true"
  USER_INPUT:    # Value from host environment

# Array syntax
environment:
  - RACK_ENV=development
  - SHOW=true
  - USER_INPUT   # Value from host environment
```

Boolean values (true, false, yes, no) should be enclosed in quotes.

When both `env_file` and `environment` are set, `environment` takes precedence.

## env_file

Adds environment variables from file(s).

```yaml
# Single file
env_file: .env

# Multiple files (processed top to bottom)
env_file:
  - ./a.env
  - ./b.env
```

### env_file with options

```yaml
env_file:
  - path: ./default.env
    required: true        # default
  - path: ./override.env
    required: false       # silently ignore if missing
  - path: ./raw.env
    format: raw           # no interpolation
```

### Env file format

Each line in an `.env` file uses `VAR[=[VAL]]` format:

```bash
# Comments start with #
RACK_ENV=development
VAR="quoted value"
VAR='literal $VALUE'        # Single quotes = literal
VAR=VAL # inline comment    # Space before # required

# Interpolation in unquoted/double-quoted values
DB_URL=${DB_HOST:-localhost}:${DB_PORT:-5432}

# Escape sequences in double quotes
MESSAGE="line1\nline2"
```

Syntax rules:
- `VAR=VAL` -> `VAL`
- `VAR="VAL"` -> `VAL` (interpolation applied)
- `VAR='VAL'` -> `VAL` (literal, no interpolation)
- `VAR=` -> empty string
- `VAR` -> variable is unset

## Variable Interpolation

Compose files support Bash-like variable substitution:

```yaml
# Basic substitution
image: ${IMAGE_NAME}

# Default values
image: ${IMAGE_NAME:-nginx}     # default if unset or empty
image: ${IMAGE_NAME-nginx}      # default only if unset

# Required values
image: ${IMAGE_NAME:?error}     # error if unset or empty
image: ${IMAGE_NAME?error}      # error only if unset

# Nested interpolation
image: ${IMAGE:-${DEFAULT_IMAGE:-nginx}}

# Escape dollar sign
command: "echo $$NOT_INTERPOLATED"
```
