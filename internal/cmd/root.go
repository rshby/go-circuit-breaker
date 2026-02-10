package cmd

import (
	"go-circuit-breaker/config"
	"go-circuit-breaker/internal/logger"
	"log"

	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use:   "go-circuit-breaker",
	Short: "go-circuit-breaker",
	Long:  "go-circuit-breaker",
}

func init() {
	logger.SetupLogger()
	config.LoadConfig()
}

func Execute() {
	if err := RootCmd.Execute(); err != nil {
		log.Fatal(err)
	}
}
