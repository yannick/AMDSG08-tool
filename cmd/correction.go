package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var correctionCmd = &cobra.Command{
	Use:   "correction",
	Short: "Manage temperature correction values",
}

var correctionGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Read temperature correction values",
	RunE:  runCorrectionGet,
}

var correctionSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set a temperature correction value",
	Long:  "Set a temperature correction offset for a channel. Positive values increase the reading, negative values decrease it.",
	RunE:  runCorrectionSet,
}

func init() {
	rootCmd.AddCommand(correctionCmd)
	correctionCmd.AddCommand(correctionGetCmd)
	correctionCmd.AddCommand(correctionSetCmd)

	correctionGetCmd.Flags().IntP("channel", "c", 0, "channel number (1-8, 0=all)")
	correctionSetCmd.Flags().IntP("channel", "c", 0, "channel number (1-8, required)")
	correctionSetCmd.Flags().Float64P("value", "v", 0, "correction value in °C")
	correctionSetCmd.MarkFlagRequired("channel")
	correctionSetCmd.MarkFlagRequired("value")
}

func runCorrectionGet(cmd *cobra.Command, args []string) error {
	channel, _ := cmd.Flags().GetInt("channel")

	if channel < 0 || channel > 8 {
		return fmt.Errorf("invalid channel %d: must be 0 (all) or 1-8", channel)
	}

	dev, err := connectDevice()
	if err != nil {
		return err
	}
	defer dev.Close()

	if channel > 0 {
		val, err := dev.ReadCorrection(channel)
		if err != nil {
			return err
		}
		fmt.Printf("Channel %d correction: %+.1f °C\n", channel, val)
	} else {
		vals, err := dev.ReadCorrections()
		if err != nil {
			return err
		}
		for i, v := range vals {
			fmt.Printf("Channel %d correction: %+.1f °C\n", i+1, v)
		}
	}
	return nil
}

func runCorrectionSet(cmd *cobra.Command, args []string) error {
	channel, _ := cmd.Flags().GetInt("channel")
	value, _ := cmd.Flags().GetFloat64("value")

	if channel < 1 || channel > 8 {
		return fmt.Errorf("invalid channel %d: must be 1-8", channel)
	}

	dev, err := connectDevice()
	if err != nil {
		return err
	}
	defer dev.Close()

	if err := dev.SetCorrection(channel, value); err != nil {
		return err
	}
	fmt.Printf("Channel %d correction set to %+.1f °C\n", channel, value)
	return nil
}
