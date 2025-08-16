package main

import (
	"fmt"
	"log/slog"
	"time"

	"ableton-rpc/internal/process"

	"github.com/hugolgst/rich-go/client"
)

// TickerInterval The interval at which we check running processes
const TickerInterval = 5

// DiscordAppId The discord app id found in the developer dashboard
const DiscordAppId = "1402798177584812113"

func main() {
	wasRunning := false
	appName := ""
	ticker := time.NewTicker(TickerInterval * time.Second)
	defer ticker.Stop()

	processDetector := process.NewProcessDetector()
	appNames := processDetector.GetPossibleProcessNames()

	for {
		slog.Info("Checking for running processes")
		<-ticker.C

		discoveredProcessName, err := processDetector.GetProcessRunStatus(appNames)
		if err != nil {
			slog.Error("Error getting process run", "err", err)
			continue
		}

		if discoveredProcessName != "" && !wasRunning {
			appName = discoveredProcessName

			slog.Info("Connecting to Discord...")
			err := client.Login(DiscordAppId)
			if err != nil {
				slog.Error("Error logging in", "err", err)
			}
			slog.Info("Discord connected")
			slog.Info(fmt.Sprintf("%s started", discoveredProcessName))
			now := time.Now()
			err = client.SetActivity(client.Activity{
				Details:    "Producing a banger",
				LargeImage: "ableton12_logo",
				LargeText:  "Ableton Live 12",
				Timestamps: &client.Timestamps{
					Start: &now,
				},
			})
			if err != nil {
				slog.Error("Error setting activity", "err", err)
			}
			wasRunning = true
		} else if discoveredProcessName == "" && wasRunning {
			slog.Info(fmt.Sprintf(fmt.Sprintf("%s stopped", appName)))
			slog.Info("Disconnecting from Discord...")
			client.Logout()
			slog.Info("Discord disconnected")
			appName = ""
			wasRunning = false
		}
	}
}
