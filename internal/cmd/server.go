package cmd

import (
	"context"
	"fmt"
	"go-circuit-breaker/config"
	"go-circuit-breaker/internal/controller/middleware"
	internalHttp "go-circuit-breaker/internal/http"
	httpClient "go-circuit-breaker/internal/http/client"
	"go-circuit-breaker/tracing"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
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
	// connect to OTLP
	traceProvider, err := tracing.SetupTraceConnection(context.Background())
	if err != nil {
		logrus.Fatal(err)
	}

	defer func() {
		ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		_ = traceProvider.Shutdown(ctxShutdown)
	}()

	// create http client
	httpclient := httpClient.NewClient()

	// gin
	app := gin.Default()

	// use middleware
	app.Use(middleware.TraceMiddleware())

	// register router
	internalHttp.SetupEndpoint(app, httpclient)

	// create http service
	httpServer := http.Server{
		Addr:    fmt.Sprintf(":%d", config.AppPort()),
		Handler: app,
	}

	// channel
	chanSignal := make(chan os.Signal, 1)
	chanServerError := make(chan error, 1)

	signal.Notify(chanSignal, os.Interrupt, syscall.SIGTERM)

	go func() {
		logrus.Infof("Running HTTP Server on Port %d⌛️", config.AppPort())
		if errListen := httpServer.ListenAndServe(); errListen != nil && errListen != http.ErrServerClosed {
			logrus.Error(errListen)
			chanServerError <- errListen

		}
	}()

	// block thread
	select {
	case e := <-chanServerError:
		logrus.Error(e)
	case _ = <-chanSignal:
		logrus.Infof("receive interrupt terminate⚠️")
	}

	// close http server
	ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_ = httpServer.Shutdown(ctxShutdown)

	logrus.Infof("Exit Server💔")
}
