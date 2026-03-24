package device

import "fmt"

// Temperature input registers (FC 0x04).
const (
	RegTempInput     uint16 = 0x0000 // 0x0000-0x0007: channels 1-8
	RegTempInputCount       = 8
)

// Temperature holding registers (FC 0x03).
const (
	RegTempHolding uint16 = 0x00A0 // 0x00A0-0x00A7: channels 1-8
)

// Temperature correction registers (FC 0x03 read, 0x06 write).
const (
	RegCorrection uint16 = 0x00C0 // 0x00C0-0x00C7: channels 1-8
)

// Configuration registers.
const (
	RegAutoReport uint16 = 0x00F6 // 0=disabled, 1-255=seconds
	RegProductID  uint16 = 0x00F7 // Read-only, SKU
	RegReset      uint16 = 0x00FB // Write 0x0000 to factory reset
	RegDelay      uint16 = 0x00FC // 0-25 (x40ms)
	RegAddress    uint16 = 0x00FD // 1-247
	RegBaudRate   uint16 = 0x00FE // 0-7
	RegParity     uint16 = 0x00FF // 0-2
)

const MaxChannels = 8

// TempToFloat converts a raw 16-bit register value to degrees Celsius.
// Values are signed: bit 15 = sign, unit = 0.1°C.
func TempToFloat(raw uint16) float64 {
	val := int16(raw)
	return float64(val) / 10.0
}

// FloatToTemp converts degrees Celsius to a 16-bit register value.
func FloatToTemp(v float64) uint16 {
	val := int16(v * 10)
	return uint16(val)
}

// BaudRateCode maps baud rate integers to register codes.
var baudRateCodes = map[int]uint16{
	1200:   0,
	2400:   1,
	4800:   2,
	9600:   3,
	19200:  4,
	38400:  5,
	57600:  6,
	115200: 7,
}

// BaudRateValues is the reverse mapping: code → baud rate.
var baudRateValues = map[uint16]int{
	0: 1200,
	1: 2400,
	2: 4800,
	3: 9600,
	4: 19200,
	5: 38400,
	6: 57600,
	7: 115200,
}

func BaudRateToCode(baud int) (uint16, error) {
	code, ok := baudRateCodes[baud]
	if !ok {
		return 0, fmt.Errorf("unsupported baud rate %d: valid values are 1200, 2400, 4800, 9600, 19200, 38400, 57600, 115200", baud)
	}
	return code, nil
}

func CodeToBaudRate(code uint16) (int, error) {
	baud, ok := baudRateValues[code]
	if !ok {
		return 0, fmt.Errorf("unknown baud rate code %d", code)
	}
	return baud, nil
}

// Parity mappings.
var parityCodes = map[string]uint16{
	"none": 0,
	"even": 1,
	"odd":  2,
}

var parityValues = map[uint16]string{
	0: "none",
	1: "even",
	2: "odd",
}

func ParityToCode(parity string) (uint16, error) {
	code, ok := parityCodes[parity]
	if !ok {
		return 0, fmt.Errorf("unsupported parity %q: valid values are none, even, odd", parity)
	}
	return code, nil
}

func CodeToParity(code uint16) (string, error) {
	p, ok := parityValues[code]
	if !ok {
		return "", fmt.Errorf("unknown parity code %d", code)
	}
	return p, nil
}
