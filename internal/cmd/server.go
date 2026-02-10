package cmd

import (
	"go-circuit-breaker/config"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var ServerCmd = &cobra.Command{
	Use:   "server",
	Long:  "running server",
	Short: "run server",
	Run:   runServer,
}

func init() {
	RootCmd.AddCommand(ServerCmd)
}

func runServer(cmd *cobra.Command, args []string) {
	logrus.Info("masuk ke main")
	logrus.Infof("port %d", config.AppPort())
}
