package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Read or write device configuration",
}

var configGetCmd = &cobra.Command{
	Use:   "get [setting]",
	Short: "Read device configuration",
	Long: `Read device configuration settings. Without arguments, shows all settings.

Available settings: address, baudrate, parity, autoreport, delay, productid`,
	Args: cobra.MaximumNArgs(1),
	RunE: runConfigGet,
}

var configSetCmd = &cobra.Command{
	Use:   "set <setting> <value>",
	Short: "Write a device configuration setting",
	Long: `Write a device configuration setting.

Available settings:
  address     Slave address (1-247)
  baudrate    Baud rate (1200, 2400, 4800, 9600, 19200, 38400, 57600, 115200)
  parity      Parity (none, even, odd)
  autoreport  Auto-report interval in seconds (0=disabled, 1-255)
  delay       Command return delay (0-25, unit: 40ms)

Note: baudrate and parity changes require a device power cycle.`,
	Args: cobra.ExactArgs(2),
	RunE: runConfigSet,
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configSetCmd)
}

func runConfigGet(cmd *cobra.Command, args []string) error {
	dev, err := connectDevice()
	if err != nil {
		return err
	}
	defer dev.Close()

	if len(args) == 0 {
		cfg, err := dev.ReadConfig()
		if err != nil {
			return err
		}
		fmt.Printf("Address:     %d\n", cfg.Address)
		fmt.Printf("Baud rate:   %d\n", cfg.BaudRate)
		fmt.Printf("Parity:      %s\n", cfg.Parity)
		fmt.Printf("Auto-report: %d", cfg.AutoReport)
		if cfg.AutoReport == 0 {
			fmt.Print(" (disabled)")
		} else {
			fmt.Printf(" (every %d seconds)", cfg.AutoReport)
		}
		fmt.Println()
		fmt.Printf("Delay:       %d (%d ms)\n", cfg.Delay, int(cfg.Delay)*40)
		fmt.Printf("Product ID:  %d\n", cfg.ProductID)
		return nil
	}

	switch args[0] {
	case "address":
		cfg, err := dev.ReadConfig()
		if err != nil {
			return err
		}
		fmt.Printf("Address: %d\n", cfg.Address)

	case "baudrate":
		baud, err := dev.ReadBaudRate()
		if err != nil {
			return err
		}
		fmt.Printf("Baud rate: %d\n", baud)

	case "parity":
		parity, err := dev.ReadParity()
		if err != nil {
			return err
		}
		fmt.Printf("Parity: %s\n", parity)

	case "autoreport":
		val, err := dev.ReadAutoReport()
		if err != nil {
			return err
		}
		fmt.Printf("Auto-report: %d", val)
		if val == 0 {
			fmt.Print(" (disabled)")
		} else {
			fmt.Printf(" (every %d seconds)", val)
		}
		fmt.Println()

	case "delay":
		val, err := dev.ReadDelay()
		if err != nil {
			return err
		}
		fmt.Printf("Delay: %d (%d ms)\n", val, int(val)*40)

	case "productid":
		val, err := dev.ReadProductID()
		if err != nil {
			return err
		}
		fmt.Printf("Product ID: %d\n", val)

	default:
		return fmt.Errorf("unknown setting %q: valid settings are address, baudrate, parity, autoreport, delay, productid", args[0])
	}
	return nil
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	setting := args[0]
	value := args[1]

	dev, err := connectDevice()
	if err != nil {
		return err
	}
	defer dev.Close()

	switch setting {
	case "address":
		v, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid address %q: %w", value, err)
		}
		if err := dev.SetAddress(uint8(v)); err != nil {
			return err
		}
		fmt.Printf("Address set to %d\n", v)

	case "baudrate":
		v, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid baud rate %q: %w", value, err)
		}
		if err := dev.SetBaudRate(v); err != nil {
			return err
		}
		fmt.Printf("Baud rate set to %d (power cycle required)\n", v)

	case "parity":
		if err := dev.SetParity(value); err != nil {
			return err
		}
		fmt.Printf("Parity set to %s (power cycle required)\n", value)

	case "autoreport":
		v, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid auto-report value %q: %w", value, err)
		}
		if v < 0 || v > 255 {
			return fmt.Errorf("auto-report must be 0-255, got %d", v)
		}
		if err := dev.SetAutoReport(uint8(v)); err != nil {
			return err
		}
		if v == 0 {
			fmt.Println("Auto-report disabled")
		} else {
			fmt.Printf("Auto-report set to %d seconds\n", v)
		}

	case "delay":
		v, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("invalid delay value %q: %w", value, err)
		}
		if err := dev.SetDelay(uint8(v)); err != nil {
			return err
		}
		fmt.Printf("Delay set to %d (%d ms)\n", v, v*40)

	default:
		return fmt.Errorf("unknown setting %q: valid settings are address, baudrate, parity, autoreport, delay", setting)
	}
	return nil
}
