package cmd

import (
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"tcb-be/cmd/api"
	"tcb-be/pkg/common/log"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use: "tcb",
}

func init() {
	cobra.OnInitialize(initConfig)
	rootCmd.AddCommand(api.Cmd)
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is .env)")
}

func initConfig() {
	log.Init()
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		// Find and read the config file from the working directory.
		viper.SetConfigFile(".env")
	}
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		panic(err)
	}
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		panic(err)
	}
}
