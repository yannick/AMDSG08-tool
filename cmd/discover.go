package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var discoverCmd = &cobra.Command{
	Use:   "discover",
	Short: "Discover the device address on the RS485 bus",
	Long:  "Queries the RS485 bus using broadcast address 0xFF to find the device address.\nWARNING: Only one device may be connected to the bus when using this command.",
	RunE:  runDiscover,
}

func init() {
	rootCmd.AddCommand(discoverCmd)
}

func runDiscover(cmd *cobra.Command, args []string) error {
	dev, err := connectDevice()
	if err != nil {
		return err
	}
	defer dev.Close()

	addr, err := dev.ReadAddress()
	if err != nil {
		return fmt.Errorf("discovering address: %w", err)
	}

	fmt.Printf("Device address: %d (0x%02X)\n", addr, addr)
	return nil
}
