package device

import (
	"fmt"
	"time"

	"github.com/simonvetter/modbus"
)

type Device struct {
	client  *modbus.ModbusClient
	address uint8
}

type Config struct {
	Address    uint8
	BaudRate   int
	Parity     string
	AutoReport uint8
	Delay      uint8
	ProductID  uint16
}

func New(port string, baudrate int, parity string, address uint8, timeout time.Duration) (*Device, error) {
	var mbParity uint
	switch parity {
	case "none":
		mbParity = modbus.PARITY_NONE
	case "even":
		mbParity = modbus.PARITY_EVEN
	case "odd":
		mbParity = modbus.PARITY_ODD
	default:
		return nil, fmt.Errorf("unsupported parity %q", parity)
	}

	client, err := modbus.NewClient(&modbus.ClientConfiguration{
		URL:      "rtu://" + port,
		Speed:    uint(baudrate),
		DataBits: 8,
		Parity:   mbParity,
		StopBits: 1,
		Timeout:  timeout,
	})
	if err != nil {
		return nil, fmt.Errorf("creating modbus client: %w", err)
	}

	if err := client.Open(); err != nil {
		return nil, fmt.Errorf("opening serial port %s: %w", port, err)
	}

	client.SetUnitId(address)

	return &Device{client: client, address: address}, nil
}

func (d *Device) Close() {
	if d.client != nil {
		d.client.Close()
	}
}

// ReadTemperatures reads all 8 DS18B20 channels via FC 0x04 (input registers).
func (d *Device) ReadTemperatures() ([]float64, error) {
	regs, err := d.client.ReadRegisters(RegTempInput, RegTempInputCount, modbus.INPUT_REGISTER)
	if err != nil {
		return nil, fmt.Errorf("reading temperatures: %w", err)
	}

	temps := make([]float64, len(regs))
	for i, raw := range regs {
		temps[i] = TempToFloat(raw)
	}
	return temps, nil
}

// ReadTemperature reads a single channel (1-8) via FC 0x04.
func (d *Device) ReadTemperature(channel int) (float64, error) {
	if channel < 1 || channel > MaxChannels {
		return 0, fmt.Errorf("invalid channel %d: must be 1-%d", channel, MaxChannels)
	}

	reg, err := d.client.ReadRegister(RegTempInput+uint16(channel-1), modbus.INPUT_REGISTER)
	if err != nil {
		return 0, fmt.Errorf("reading channel %d temperature: %w", channel, err)
	}
	return TempToFloat(reg), nil
}

// ReadCorrections reads all 8 correction values.
func (d *Device) ReadCorrections() ([]float64, error) {
	regs, err := d.client.ReadRegisters(RegCorrection, MaxChannels, modbus.HOLDING_REGISTER)
	if err != nil {
		return nil, fmt.Errorf("reading corrections: %w", err)
	}

	vals := make([]float64, len(regs))
	for i, raw := range regs {
		vals[i] = TempToFloat(raw)
	}
	return vals, nil
}

// ReadCorrection reads the correction value for a single channel (1-8).
func (d *Device) ReadCorrection(channel int) (float64, error) {
	if channel < 1 || channel > MaxChannels {
		return 0, fmt.Errorf("invalid channel %d: must be 1-%d", channel, MaxChannels)
	}

	reg, err := d.client.ReadRegister(RegCorrection+uint16(channel-1), modbus.HOLDING_REGISTER)
	if err != nil {
		return 0, fmt.Errorf("reading channel %d correction: %w", channel, err)
	}
	return TempToFloat(reg), nil
}

// SetCorrection sets the correction value for a channel (1-8) in °C.
func (d *Device) SetCorrection(channel int, value float64) error {
	if channel < 1 || channel > MaxChannels {
		return fmt.Errorf("invalid channel %d: must be 1-%d", channel, MaxChannels)
	}

	raw := FloatToTemp(value)
	err := d.client.WriteRegister(RegCorrection+uint16(channel-1), raw)
	if err != nil {
		return fmt.Errorf("setting channel %d correction: %w", channel, err)
	}
	return nil
}

// ReadConfig reads all device configuration registers.
func (d *Device) ReadConfig() (*Config, error) {
	addr, err := d.readRegister(RegAddress)
	if err != nil {
		return nil, fmt.Errorf("reading address: %w", err)
	}

	baudCode, err := d.readRegister(RegBaudRate)
	if err != nil {
		return nil, fmt.Errorf("reading baud rate: %w", err)
	}
	baud, err := CodeToBaudRate(baudCode)
	if err != nil {
		return nil, err
	}

	parityCode, err := d.readRegister(RegParity)
	if err != nil {
		return nil, fmt.Errorf("reading parity: %w", err)
	}
	par, err := CodeToParity(parityCode)
	if err != nil {
		return nil, err
	}

	autoReport, err := d.readRegister(RegAutoReport)
	if err != nil {
		return nil, fmt.Errorf("reading auto-report: %w", err)
	}

	delay, err := d.readRegister(RegDelay)
	if err != nil {
		return nil, fmt.Errorf("reading delay: %w", err)
	}

	productID, err := d.readRegister(RegProductID)
	if err != nil {
		return nil, fmt.Errorf("reading product ID: %w", err)
	}

	return &Config{
		Address:    uint8(addr),
		BaudRate:   baud,
		Parity:     par,
		AutoReport: uint8(autoReport),
		Delay:      uint8(delay),
		ProductID:  productID,
	}, nil
}

// ReadAddress discovers the device address using broadcast address 0xFF.
func (d *Device) ReadAddress() (uint8, error) {
	d.client.SetUnitId(0xFF)
	defer d.client.SetUnitId(d.address)

	reg, err := d.client.ReadRegister(RegAddress, modbus.HOLDING_REGISTER)
	if err != nil {
		return 0, fmt.Errorf("reading address: %w", err)
	}
	return uint8(reg), nil
}

// SetAddress sets a new slave address (1-247).
func (d *Device) SetAddress(addr uint8) error {
	if addr < 1 || addr > 247 {
		return fmt.Errorf("invalid address %d: must be 1-247", addr)
	}
	return d.writeRegister(RegAddress, uint16(addr))
}

// ReadBaudRate reads the current baud rate setting.
func (d *Device) ReadBaudRate() (int, error) {
	code, err := d.readRegister(RegBaudRate)
	if err != nil {
		return 0, err
	}
	return CodeToBaudRate(code)
}

// SetBaudRate sets the baud rate. Requires power cycle to take effect.
func (d *Device) SetBaudRate(baud int) error {
	code, err := BaudRateToCode(baud)
	if err != nil {
		return err
	}
	return d.writeRegister(RegBaudRate, code)
}

// ReadParity reads the current parity setting.
func (d *Device) ReadParity() (string, error) {
	code, err := d.readRegister(RegParity)
	if err != nil {
		return "", err
	}
	return CodeToParity(code)
}

// SetParity sets the parity. Requires power cycle to take effect.
func (d *Device) SetParity(parity string) error {
	code, err := ParityToCode(parity)
	if err != nil {
		return err
	}
	return d.writeRegister(RegParity, code)
}

// ReadAutoReport reads the auto-report interval (0=disabled, 1-255=seconds).
func (d *Device) ReadAutoReport() (uint8, error) {
	reg, err := d.readRegister(RegAutoReport)
	if err != nil {
		return 0, err
	}
	return uint8(reg), nil
}

// SetAutoReport sets the auto-report interval (0=disabled, 1-255=seconds).
func (d *Device) SetAutoReport(seconds uint8) error {
	return d.writeRegister(RegAutoReport, uint16(seconds))
}

// ReadDelay reads the command return delay (0-25, unit: 40ms).
func (d *Device) ReadDelay() (uint8, error) {
	reg, err := d.readRegister(RegDelay)
	if err != nil {
		return 0, err
	}
	return uint8(reg), nil
}

// SetDelay sets the command return delay (0-25, unit: 40ms).
func (d *Device) SetDelay(value uint8) error {
	if value > 25 {
		return fmt.Errorf("invalid delay %d: must be 0-25 (value x 40ms)", value)
	}
	return d.writeRegister(RegDelay, uint16(value))
}

// ReadProductID reads the product ID (SKU).
func (d *Device) ReadProductID() (uint16, error) {
	return d.readRegister(RegProductID)
}

// FactoryReset sends the factory reset command.
func (d *Device) FactoryReset() error {
	d.client.SetUnitId(0xFF)
	defer d.client.SetUnitId(d.address)

	return d.writeRegister(RegReset, 0x0000)
}

func (d *Device) readRegister(addr uint16) (uint16, error) {
	return d.client.ReadRegister(addr, modbus.HOLDING_REGISTER)
}

func (d *Device) writeRegister(addr uint16, value uint16) error {
	return d.client.WriteRegister(addr, value)
}
