package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"time"

	"github.com/spf13/cobra"
)

var tempCmd = &cobra.Command{
	Use:   "temp",
	Short: "Read DS18B20 temperature values",
	Long:  "Read temperature values from one or all 8 DS18B20 channels.",
	RunE:  runTemp,
}

func init() {
	rootCmd.AddCommand(tempCmd)
	tempCmd.Flags().IntP("channel", "c", 0, "channel number (1-8, 0=all)")
	tempCmd.Flags().BoolP("watch", "w", false, "continuously poll temperatures")
	tempCmd.Flags().DurationP("interval", "i", 2*time.Second, "polling interval for --watch")
	tempCmd.Flags().Bool("json", false, "output as JSON")
}

func runTemp(cmd *cobra.Command, args []string) error {
	channel, _ := cmd.Flags().GetInt("channel")
	watch, _ := cmd.Flags().GetBool("watch")
	interval, _ := cmd.Flags().GetDuration("interval")
	jsonOut, _ := cmd.Flags().GetBool("json")

	if channel < 0 || channel > 8 {
		return fmt.Errorf("invalid channel %d: must be 0 (all) or 1-8", channel)
	}

	dev, err := connectDevice()
	if err != nil {
		return err
	}
	defer dev.Close()

	readOnce := func() error {
		if channel > 0 {
			temp, err := dev.ReadTemperature(channel)
			if err != nil {
				return err
			}
			if jsonOut {
				data, _ := json.Marshal(map[string]interface{}{
					"channel":     channel,
					"temperature": temp,
					"unit":        "°C",
				})
				fmt.Println(string(data))
			} else {
				fmt.Printf("Channel %d: %.1f °C\n", channel, temp)
			}
		} else {
			temps, err := dev.ReadTemperatures()
			if err != nil {
				return err
			}
			if jsonOut {
				type chTemp struct {
					Channel     int     `json:"channel"`
					Temperature float64 `json:"temperature"`
					Unit        string  `json:"unit"`
				}
				out := make([]chTemp, len(temps))
				for i, t := range temps {
					out[i] = chTemp{Channel: i + 1, Temperature: t, Unit: "°C"}
				}
				data, _ := json.MarshalIndent(out, "", "  ")
				fmt.Println(string(data))
			} else {
				for i, t := range temps {
					fmt.Printf("Channel %d: %7.1f °C\n", i+1, t)
				}
			}
		}
		return nil
	}

	if err := readOnce(); err != nil {
		return err
	}

	if watch {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt)
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-sig:
				return nil
			case <-ticker.C:
				fmt.Println("---")
				if err := readOnce(); err != nil {
					fmt.Fprintf(os.Stderr, "error: %v\n", err)
				}
			}
		}
	}

	return nil
}
