# AMDSG08 — 8-Channel DS18B20 Temperature Sensor Collector

## Overview

The AMDSG08 is an 8-channel DS18B20 temperature sensor collector that communicates over **RS485** using the **MODBUS RTU** protocol. It reads temperatures from up to 8 DS18B20 sensors and exposes them via standard MODBUS registers.

**Product ID (SKU):** 2508

## Communication Defaults

| Parameter   | Default         |
|-------------|-----------------|
| Baud rate   | 9600 bps        |
| Data bits   | 8               |
| Parity      | None            |
| Stop bits   | 1               |
| Protocol    | MODBUS RTU      |
| Address     | 1               |

> All MODBUS commands must be in **HEX**. The slave address in the command must match the device's configured address.

### Querying Unknown Device Address

If you don't know the current device address, send:

```
FF 03 00 FD 00 01 00 24
```

> **Warning:** Only one device may be on the RS485 bus when using address `0xFF` for discovery.

---

## Supported Function Codes

| Function Code | Name                    | Description                                          |
|---------------|-------------------------|------------------------------------------------------|
| `0x03`        | Read Holding Registers  | Read temperature values and configuration registers   |
| `0x04`        | Read Input Registers    | Read temperature values (channels 1–8)               |
| `0x06`        | Write Single Register   | Write a single configuration register                |
| `0x10` (16)   | Write Multiple Registers| Write multiple configuration registers               |

All states are mapped into the **4xxxx** register range (holding registers). Temperature values can be read via both FC `0x04` (input registers) and FC `0x03` (holding registers).

---

## Register Map

### Temperature Registers (Read-Only)

| Register Address | PLC Address   | Description                         | Unit   | R/W |
|------------------|---------------|-------------------------------------|--------|-----|
| `0x0000`–`0x0007`| 30001–30008  | DS18B20 temperature (ch 1–8) via FC04 | 0.1 °C | R   |
| `0x00A0`–`0x00A7`| 40161–40168  | DS18B20 temperature (ch 1–8) via FC03 | 0.1 °C | R   |

### Temperature Correction Registers (Read/Write)

| Register Address | PLC Address   | Description                         | Unit   | R/W |
|------------------|---------------|-------------------------------------|--------|-----|
| `0x00C0`–`0x00C7`| 40193–40200  | Temperature correction (ch 1–8)     | 0.1 °C | R/W |

### Configuration Registers

| Register Address | PLC Address | Description                   | Values / Range         | R/W |
|------------------|-------------|-------------------------------|------------------------|-----|
| `0x00F6` (246)   | 40247       | Auto-report interval          | 0 = disabled (default), 1–255 = seconds | R/W |
| `0x00F7` (247)   | 40248       | Product ID                    | 2508 (AMDSG08)         | R   |
| `0x00FB` (251)   | 40252       | Factory reset                 | Write `0x0000` to reset | R/W |
| `0x00FC` (252)   | 40253       | Command return delay          | 0–25 (unit: 40 ms)     | R/W |
| `0x00FD` (253)   | 40254       | RS485 slave address           | 1–247                  | R/W |
| `0x00FE` (254)   | 40255       | Baud rate                     | 0–7 (see table below)  | R/W |
| `0x00FF` (255)   | 40256       | Parity                        | 0–2 (see table below)  | R/W |

---

## Temperature Reading

Temperature values are returned as **signed 16-bit integers** in units of **0.1 °C**.

- **Highest bit = 0** → positive temperature
- **Highest bit = 1** → negative temperature (subtract 65536 or add 1 to get the value)

**Example:** Return value `0x00DB` = 219 decimal → 219 / 10 = **21.9 °C**

### Method 1: Read via Function Code 0x04 (Input Registers)

- Register address: `0x0000`–`0x0007` (channels 1–8)
- PLC address: 30001–30008

**Read channel 1 (slave address 1):**

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `01 04 00 00 00 01 31 CA`          |
| Response  | `01 04 02 00 DB F9 6B`             |

### Method 2: Read via Function Code 0x03 (Holding Registers)

- Register address: `0x00A0`–`0x00A7` (channels 1–8)
- PLC address: 40161–40168

**Read channel 1 (slave address 1):**

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `01 03 00 A0 00 01 84 28`          |
| Response  | `01 03 02 00 DB F8 1F`             |

### Reading Multiple Channels

To read all 8 channels at once, set the read count to `0x0008`:

- Via FC04: `01 04 00 00 00 08 F1 CC` (registers `0x0000`–`0x0007`)
- Via FC03: `01 03 00 A0 00 08 44 2C` (registers `0x00A0`–`0x00A7`)

---

## Temperature Correction

If a sensor reads with an error exceeding 1%, you can apply a correction offset per channel.

- Register address: `0x00C0`–`0x00C7` (channels 1–8)
- PLC address: 40193–40200
- Function codes: Write `0x06` / `0x10`, Read `0x03`
- Unit: 0.1 °C (signed, highest bit = sign)

**Positive number** → increases the reading
**Negative number** → decreases the reading

### Example

The correct temperature is 25.5 °C but the sensor reads 26.4 °C (0.9 °C too high). Apply a correction of -0.9 °C:

The value for -9 (i.e., -0.9 °C) in unsigned 16-bit is `65536 - 9 = 65527 = 0xFFF7`. However, the PDF example uses `0x0009` with the sign convention:

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `01 06 00 C0 00 09 49 F0`          |
| Response  | `01 06 00 C0 00 09 49 F0`          |

> The response frame is identical to the send frame for write operations.

---

## RS485 Slave Address

- Register address: `0x00FD` (253)
- PLC address: 40254
- Valid range: **1–247** (0x01–0xF7)
- Function codes: Write `0x06` / `0x10`, Read `0x03`

### Set Address

**Set address to 2 (known current address = 1):**

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `01 06 00 FD 00 02 99 FB`          |
| Response  | `01 06 00 FD 00 02 99 FB`          |

**Set address to 2 (unknown current address, use 0xFF):**

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `FF 06 00 FD 00 02 8C 25`          |
| Response  | `FF 06 00 FD 00 02 8C 25`          |

### Read Address

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `FF 03 00 FD 00 01 00 24`          |
| Response  | `FF 03 02 00 01 50 50`             |

> **Warning:** When using address `0xFF` for read/write, only **one device** may be on the RS485 bus.

---

## Baud Rate

- Register address: `0x00FE` (254)
- PLC address: 40255
- Function codes: Write `0x06` / `0x10`, Read `0x03`

### Baud Rate Values

| Value | Baud Rate  |
|-------|------------|
| 0     | 1200       |
| 1     | 2400       |
| 2     | 4800       |
| 3     | **9600** (default) |
| 4     | 19200      |
| 5     | 38400      |
| 6     | 57600      |
| 7     | 115200     |
| >7    | Factory reset triggered |

### Set Baud Rate

**Set baud rate to 4800 (value = 2):**

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `01 06 00 FE 00 02 69 FB`          |
| Response  | `01 06 00 FE 00 02 69 FB`          |

### Read Baud Rate

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `01 03 00 FE 00 01 E5 FA`          |
| Response  | `01 03 02 00 03 F8 45`             |

Response value `0x0003` → baud rate is 9600 bps.

> **Important:** The baud rate change only takes effect after **power cycling** the device.

> **Note:** Setting a value greater than 7 triggers a **factory reset**.

---

## Parity

- Register address: `0x00FF` (255)
- PLC address: 40256
- Function codes: Write `0x06` / `0x10`, Read `0x03`

### Parity Values

| Value | Parity     |
|-------|------------|
| 0     | **None** (default) |
| 1     | Even       |
| 2     | Odd        |
| >2    | Resets to None (0) on next power cycle |

### Set Parity

**Set parity to Even (value = 1):**

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `01 06 00 FF 00 01 78 3A`          |
| Response  | `01 06 00 FF 00 01 78 3A`          |

> **Important:** The parity change only takes effect after **power cycling** the device.

---

## Automatic Temperature Reporting

The device can automatically report temperature values at a configurable interval without polling.

- Register address: `0x00F6` (246)
- PLC address: 40247
- Function codes: Write `0x06` / `0x10`, Read `0x03`
- Range: **0–255** (0 = disabled, 1–255 = interval in seconds)

When enabled, the device automatically sends the contents of registers 160–163 (channels 1–4) at the configured interval.

### Examples

| Interval     | Send Frame                          |
|--------------|-------------------------------------|
| Disable      | `01 06 00 F6 00 00 69 F8`          |
| 1 second     | `01 06 00 F6 00 01 A8 38`          |
| 2 seconds    | `01 06 00 F6 00 02 E8 39`          |
| 3 seconds    | `01 06 00 F6 00 03 29 F9`          |
| 4 seconds    | `01 06 00 F6 00 04 68 3B`          |
| 5 seconds    | `01 06 00 F6 00 05 A9 FB`          |
| 10 seconds   | `01 06 00 F6 00 0A F9 FF`          |

---

## Command Return Delay

Controls the time delay before the device sends a response.

- Register address: `0x00FC` (252)
- PLC address: 40253
- Function codes: Write `0x06` / `0x10`, Read `0x03`
- Range: **0–25**
- Formula: **delay (ms) = value x 40**
- Maximum: 1000 ms (value = 25)

> Setting a value greater than 25 resets the delay to the initialized default (0).

### Example

**Set return delay to 200 ms (value = 5):**

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `01 06 00 FC 00 05 89 F9`          |
| Response  | `01 06 00 FC 00 05 89 F9`          |

**Reset delay to default:**

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `01 06 00 FC 00 20 48 22`          |
| Response  | `01 06 00 FC 00 20 48 22`          |

---

## Factory Reset

Two methods are available to restore factory settings:

### Method 1: MODBUS Command

- Register address: `0x00FB` (251)
- PLC address: 40252
- Function code: Write `0x06`
- Write value: `0x0000`

| Direction | Frame                              |
|-----------|------------------------------------|
| Send      | `FF 06 00 FB 00 00 ED E5`          |
| Response  | `FF 06 00 FB 00 00 ED E5`          |

> Must be sent at the **current baud rate** of the device.

### Method 2: Hardware Reset

Short the **RES jumper** on the board for **5 seconds**, then power cycle the device.

---

## MODBUS Frame Format

### Request Frame (Read)

| Field           | Bytes | Description                    |
|-----------------|-------|--------------------------------|
| Slave Address   | 1     | Device address (0x01–0xF7)     |
| Function Code   | 1     | 0x03, 0x04                     |
| Register Address| 2     | Starting register (big-endian) |
| Read Count      | 2     | Number of registers to read    |
| CRC16           | 2     | MODBUS CRC16 (little-endian)   |

### Response Frame (Read)

| Field           | Bytes | Description                    |
|-----------------|-------|--------------------------------|
| Slave Address   | 1     | Echoed device address          |
| Function Code   | 1     | Echoed function code           |
| Byte Count      | 1     | Number of data bytes           |
| Data            | n     | Register values (big-endian)   |
| CRC16           | 2     | MODBUS CRC16 (little-endian)   |

### Request Frame (Write Single — FC 0x06)

| Field           | Bytes | Description                    |
|-----------------|-------|--------------------------------|
| Slave Address   | 1     | Device address (0x01–0xF7)     |
| Function Code   | 1     | 0x06                           |
| Register Address| 2     | Target register (big-endian)   |
| Value           | 2     | Value to write (big-endian)    |
| CRC16           | 2     | MODBUS CRC16 (little-endian)   |

### Response Frame (Write Single — FC 0x06)

The response is an **echo of the request** (identical frame).

---

## Important Notes

1. **Power cycle required** — Baud rate and parity changes only take effect after power cycling the device.
2. **Single device on bus** — When using broadcast address `0xFF` for address discovery or setting, only one device may be connected to the RS485 bus.
3. **CRC16** — All frames require a valid MODBUS CRC16 checksum. Tools like "Modbus Poll" generate this automatically; serial terminals require manual CRC calculation.
4. **Temperature encoding** — Values are signed 16-bit in 0.1 °C units. Bit 15 indicates sign (0 = positive, 1 = negative). For negative values, subtract 65536 from the unsigned value.
5. **Factory reset via baud rate** — Writing a baud rate value > 7 triggers a factory reset.
6. **Auto-report** — When enabled, the device pushes data for registers 160–163 automatically. Set to 0 to return to query mode.
