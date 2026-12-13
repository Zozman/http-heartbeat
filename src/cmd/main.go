package main

import (
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	// Setup logger
	logger := buildLogger()

	// Check HEARTBEAT_URL
	heartbeatUrl, heartbeatUrlDefined := os.LookupEnv("HEARTBEAT_URL")
	logger.Debug("HEARTBEAT_URL Provided", slog.String("url", heartbeatUrl))

	// Check INTERVAL
	interval, intervalDefined := os.LookupEnv("INTERVAL")
	var intervalValue int
	var err error
	if intervalDefined {
		intervalValue, err = strconv.Atoi(interval)
		if err != nil {
			logger.Warn("Error reading INTERVAL value", slog.Any("error", err))
			os.Exit(1)
		}
	} else {
		intervalValue = 30
	}
	logger.Debug("INTERVAL Set", slog.Int("interval", intervalValue))

	// Check TEST_URL
	testUrl, testUrlDefined := os.LookupEnv("TEST_URL")
	if testUrlDefined {
		logger.Debug("TEST_URL Provided", slog.String("url", testUrl))
	} else {
		logger.Debug("No TEST_URL Provided")
	}

	// Fail if required environmental variable is missing
	if !heartbeatUrlDefined {
		logger.Warn("Missing HEARTBEAT_URL. Please provide a HEARTBEAT_URL as an environmental variable.")
		os.Exit(1)
	}

	// Perform check along interval
	ticker := time.NewTicker(time.Duration(intervalValue) * time.Second)
	defer ticker.Stop()

	logger.Info("Heartbeat Service Started!")

	for range ticker.C {
		logger.Debug("Starting heartbeat cycle...")
		// If there is a TEST_URL, check it first before performing the heartbeat
		if testUrlDefined {
			logger.Debug("Checking status of TEST_URL", slog.String("url", testUrl))
			resp, err := http.Get(testUrl)
			if err != nil {
				logger.Warn("Error occurred when sending GET to TEST_URL; skipping this cycle.", slog.Any("error", err))
				continue
			} else {
				resp.Body.Close()
				logger.Debug("GET to TEST_URL returned status code", slog.String("url", testUrl), slog.Int("status", resp.StatusCode))

				if resp.StatusCode == http.StatusOK {
					logger.Debug("TEST_URL returned OK status; proceeding with this cycle...")
					sendHeartbeat(heartbeatUrl, logger)
				} else {
					logger.Debug("TEST_URL did not return OK status; skipping this cycle.")
				}
			}
			// Else just perform the heartbeat
		} else {
			logger.Debug("No TEST_URL provided, proceeding with sending heartbeat")
			sendHeartbeat(heartbeatUrl, logger)
		}
	}
}

func sendHeartbeat(targetUrl string, logger *slog.Logger) {
	logger.Debug("Sending GET request to HEARTBEAT_URL", slog.String("url", targetUrl))
	resp, err := http.Get(targetUrl)
	if err != nil {
		logger.Warn("Error occurred when sending GET to HEARTBEAT_URL; skipping this cycle.", slog.Any("error", err))
		return
	} else {
		resp.Body.Close()
		logger.Debug("GET to HEARTBEAT_URL returned status code", slog.String("url", targetUrl), slog.Int("status", resp.StatusCode))

		if resp.StatusCode == http.StatusOK {
			logger.Info("Heartbeat Sent!")
		} else {
			logger.Warn("Heartbeat URL did not return OK status", slog.Int("status", resp.StatusCode))
		}
	}
}

func buildLogger() *slog.Logger {
	// Default to info level; enable debug logs if VERBOSE is defined
	level := slog.LevelInfo
	if _, isVerboseDefined := os.LookupEnv("VERBOSE"); isVerboseDefined {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))
}
