# temp-sensor

CLI tool for the **AMDSG08** 8-channel DS18B20 temperature sensor collector over MODBUS RTU (RS485).

## Features

- Read temperature from one or all 8 DS18B20 channels
- Continuous monitoring with configurable polling interval
- JSON output for scripting and integration
- Per-channel temperature correction offsets
- Full device configuration (address, baud rate, parity, auto-report, response delay)
- Device address discovery via broadcast
- Factory reset
- Config file, flags, and environment variable support via Viper

## Requirements

- Go 1.21+ (for building from source)
- RS485 USB adapter (e.g., `/dev/ttyUSB0` on Linux, `/dev/tty.usbserial-*` on macOS)
- AMDSG08 sensor module connected via RS485

## Installation

### From source

```bash
git clone https://github.com/h15/temp-sensor.git
cd temp-sensor
make build
```

The binary is placed in `./build/temp-sensor`.

### Install to `$GOPATH/bin`

```bash
make install
```

### Cross-compile

```bash
make build-linux          # Linux amd64
make build-darwin-arm64   # macOS Apple Silicon
make build-darwin-amd64   # macOS Intel
make build-all            # All platforms
```

## Configuration

Settings are resolved in this order (highest priority first):

1. **CLI flags** (`--port`, `--baudrate`, etc.)
2. **Environment variables** (`TEMPSENSOR_DEVICE_PORT`, `TEMPSENSOR_DEVICE_BAUDRATE`, etc.)
3. **Config file** (`.temp-sensor.yaml`)
4. **Defaults**

### Config file

The tool searches for `.temp-sensor.yaml` in:
- Current directory
- `$HOME`
- `/etc/temp-sensor/`

You can also specify a path explicitly with `--config path/to/file.yaml`.

Example `.temp-sensor.yaml`:

```yaml
device:
  port: /dev/ttyUSB0
  baudrate: 9600
  parity: none
  address: 1
  timeout: 1s
```

### Environment variables

All settings can be set via environment variables prefixed with `TEMPSENSOR_`:

```bash
export TEMPSENSOR_DEVICE_PORT=/dev/ttyUSB0
export TEMPSENSOR_DEVICE_BAUDRATE=9600
export TEMPSENSOR_DEVICE_PARITY=none
export TEMPSENSOR_DEVICE_ADDRESS=1
export TEMPSENSOR_DEVICE_TIMEOUT=1s
```

### Global flags

These flags are available on every command:

| Flag | Default | Description |
|------|---------|-------------|
| `--port` | `/dev/ttyUSB0` | Serial port path |
| `--baudrate` | `9600` | Baud rate (1200–115200) |
| `--parity` | `none` | Parity: `none`, `even`, `odd` |
| `--address` | `1` | MODBUS slave address (1–247) |
| `--timeout` | `1s` | Response timeout |
| `--config` | | Path to config file |

## Usage

### Read temperatures

```bash
# Read all 8 channels
temp-sensor temp

# Read a single channel
temp-sensor temp --channel 3

# JSON output
temp-sensor temp --json

# Continuous monitoring (every 2 seconds)
temp-sensor temp --watch

# Continuous monitoring with custom interval
temp-sensor temp --watch --interval 5s

# Single channel, JSON, custom port
temp-sensor temp -c 1 --json --port /dev/tty.usbserial-110
```

Example output:

```
Channel 1:    21.9 °C
Channel 2:    22.1 °C
Channel 3:    21.7 °C
Channel 4:    22.0 °C
Channel 5:   -40.0 °C
Channel 6:   -40.0 °C
Channel 7:   -40.0 °C
Channel 8:   -40.0 °C
```

> Channels reading −40.0 °C typically indicate no sensor is connected.

### Temperature correction

Apply a per-channel offset to correct sensor drift:

```bash
# Read all corrections
temp-sensor correction get

# Read correction for channel 1
temp-sensor correction get --channel 1

# Set channel 1 correction to -0.9°C (sensor reads 0.9°C too high)
temp-sensor correction set --channel 1 --value -0.9

# Set channel 2 correction to +0.5°C (sensor reads 0.5°C too low)
temp-sensor correction set --channel 2 --value 0.5
```

### Device configuration

#### Read settings

```bash
# Show all settings
temp-sensor config get

# Show a specific setting
temp-sensor config get address
temp-sensor config get baudrate
temp-sensor config get parity
temp-sensor config get autoreport
temp-sensor config get delay
temp-sensor config get productid
```

Example output for `config get`:

```
Address:     1
Baud rate:   9600
Parity:      none
Auto-report: 0 (disabled)
Delay:       0 (0 ms)
Product ID:  2508
```

#### Write settings

```bash
# Change slave address
temp-sensor config set address 2

# Change baud rate (requires power cycle)
temp-sensor config set baudrate 19200

# Change parity (requires power cycle)
temp-sensor config set parity even

# Enable auto-report every 5 seconds
temp-sensor config set autoreport 5

# Disable auto-report
temp-sensor config set autoreport 0

# Set command return delay (value × 40ms, range 0–25)
temp-sensor config set delay 5
```

> **Important:** Baud rate and parity changes only take effect after power cycling the device.

#### Available settings

| Setting | Values | Notes |
|---------|--------|-------|
| `address` | 1–247 | MODBUS slave address |
| `baudrate` | 1200, 2400, 4800, **9600**, 19200, 38400, 57600, 115200 | Power cycle required |
| `parity` | **none**, even, odd | Power cycle required |
| `autoreport` | 0–255 | 0 = disabled, 1–255 = interval in seconds |
| `delay` | 0–25 | Command return delay (value × 40 ms) |

### Discover device address

If you don't know the device's current address, use the discover command. This sends a query using the broadcast address `0xFF`:

```bash
temp-sensor discover
```

Output:

```
Device address: 1 (0x01)
```

> **Warning:** Only one device may be on the RS485 bus when using this command.

### Factory reset

Reset the device to factory defaults:

```bash
# With confirmation prompt
temp-sensor reset

# Skip confirmation
temp-sensor reset --force
```

Factory defaults: address 1, baud rate 9600, parity none, auto-report disabled.

> The reset command uses broadcast address `0xFF`. Only one device may be on the bus.

## Makefile targets

```
$ make
build                Build binary for current platform
build-all            Build for all platforms
build-darwin-amd64   Build for macOS amd64 (Intel)
build-darwin-arm64   Build for macOS arm64 (Apple Silicon)
build-linux          Build for Linux amd64
clean                Remove build artifacts
fmt                  Format code
help                 Show this help
install              Install to $GOPATH/bin
lint                 Run go vet
test                 Run tests
tidy                 Tidy go modules
```

## Hardware notes

- The AMDSG08 uses **RS485** half-duplex communication. You need a USB-to-RS485 adapter.
- On **Linux**, the serial port is typically `/dev/ttyUSB0` or `/dev/ttyACM0`.
- On **macOS**, use `ls /dev/tty.usb*` to find your adapter (e.g., `/dev/tty.usbserial-110`).
- Channels reading **−40.0 °C** usually mean no DS18B20 sensor is connected on that channel.
- When using `discover` or `reset`, only **one device** may be connected to the RS485 bus.
- Auto-report mode pushes channels 1–4 data automatically. Set to 0 to return to polling mode.

## Protocol reference

See [`docs/amdsg08-modbus-rtu.md`](docs/amdsg08-modbus-rtu.md) for the full MODBUS register map and protocol details.

## License

MIT
