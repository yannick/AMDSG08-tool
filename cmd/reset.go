package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var resetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Factory reset the device",
	Long:  "Restore factory settings via MODBUS command (uses broadcast address 0xFF).\nWARNING: Only one device may be connected to the bus when using this command.",
	RunE:  runReset,
}

func init() {
	rootCmd.AddCommand(resetCmd)
	resetCmd.Flags().BoolP("force", "f", false, "skip confirmation prompt")
}

func runReset(cmd *cobra.Command, args []string) error {
	force, _ := cmd.Flags().GetBool("force")

	if !force {
		fmt.Print("This will restore factory settings. Are you sure? [y/N] ")
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" && answer != "yes" {
			fmt.Println("Aborted.")
			return nil
		}
	}

	dev, err := connectDevice()
	if err != nil {
		return err
	}
	defer dev.Close()

	if err := dev.FactoryReset(); err != nil {
		return fmt.Errorf("factory reset: %w", err)
	}

	fmt.Println("Factory reset command sent. Power cycle the device to complete.")
	return nil
}
