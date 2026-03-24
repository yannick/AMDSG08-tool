package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/h15/temp-sensor/internal/device"
)

var (
	cfgFile string
	version = "dev"
)

func SetVersion(v string) {
	version = v
}

var rootCmd = &cobra.Command{
	Use:   "temp-sensor",
	Short: "AMDSG08 8-channel DS18B20 temperature sensor CLI",
	Long:  "CLI tool to read temperatures and configure the AMDSG08 8-channel DS18B20 sensor collector over MODBUS RTU.",
	Version: version,
}

func Execute() error {
	rootCmd.Version = version
	return rootCmd.Execute()
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: .temp-sensor.yaml)")
	rootCmd.PersistentFlags().String("port", "/dev/ttyUSB0", "serial port")
	rootCmd.PersistentFlags().Int("baudrate", 9600, "baud rate")
	rootCmd.PersistentFlags().String("parity", "none", "parity (none, even, odd)")
	rootCmd.PersistentFlags().Int("address", 1, "MODBUS slave address (1-247)")
	rootCmd.PersistentFlags().Duration("timeout", 1*time.Second, "response timeout")

	viper.BindPFlag("device.port", rootCmd.PersistentFlags().Lookup("port"))
	viper.BindPFlag("device.baudrate", rootCmd.PersistentFlags().Lookup("baudrate"))
	viper.BindPFlag("device.parity", rootCmd.PersistentFlags().Lookup("parity"))
	viper.BindPFlag("device.address", rootCmd.PersistentFlags().Lookup("address"))
	viper.BindPFlag("device.timeout", rootCmd.PersistentFlags().Lookup("timeout"))
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err == nil {
			viper.AddConfigPath(home)
		}
		viper.AddConfigPath(".")
		viper.AddConfigPath("/etc/temp-sensor")
		viper.SetConfigName(".temp-sensor")
		viper.SetConfigType("yaml")
	}

	viper.SetEnvPrefix("TEMPSENSOR")
	viper.AutomaticEnv()

	viper.ReadInConfig()
}

func connectDevice() (*device.Device, error) {
	port := viper.GetString("device.port")
	baudrate := viper.GetInt("device.baudrate")
	parity := viper.GetString("device.parity")
	address := viper.GetInt("device.address")
	timeout := viper.GetDuration("device.timeout")

	if address < 1 || address > 247 {
		return nil, fmt.Errorf("invalid slave address %d: must be 1-247", address)
	}

	return device.New(port, baudrate, parity, uint8(address), timeout)
}
