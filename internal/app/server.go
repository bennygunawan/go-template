package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func RunServer(Engine *gin.Engine, address string, port string, logger *logrus.Entry) {
	// define signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	var serveraddr string

	// init server
	if address == "localhost" {
		serveraddr = fmt.Sprintf("localhost:%s", port)
	} else if address == "any" {
		serveraddr = fmt.Sprintf(":%s", port)
	} else {
		serveraddr = fmt.Sprintf("%s:%s", address, port)
	}
	logger.WithField("address", logrus.Fields{"address": address, "port": port, "serveraddr": serveraddr}).Info("server address")

	server := &http.Server{
		Addr:    serveraddr,
		Handler: Engine,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil {
			if err == http.ErrServerClosed {
				logger.Info("server stopped")
			} else {
				logger.Fatal(fmt.Sprintf("failed to start server %s", err))
			}
		} else {
			logger.Infof("server starting at %s", port)
		}
	}()

	// detect signal
	<-quit

	// init gracefull shutdown server
	logger.Println("shutdown server ...")
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Minute)
	defer cancel()

	// do other stuff
	logger.Info("shutting down the server")

	// double gracefull
	if err := server.Shutdown(ctx); err != nil && err != http.ErrServerClosed {
		logger.Fatal(fmt.Sprintf("failed to gracefully shut down the server %s", err))
	}
}
