package main

import (
	"fmt"
	"log/slog"
	"syscall"
	"time"
	"unsafe"

	"github.com/hugolgst/rich-go/client"
	"golang.org/x/sys/windows"
)

/*
getProcessRunStatus Searches the processes that are currently running on windows
and searches for a matching app name.

names: a slice of executable names, e.g. ["Ableton Live 12 Standard.exe", "Ableton Live 12 Suite.exe"]

Returns the name of the discovered process or an empty string if otherwise
Returns an error if there was an issue accessing the process list
*/
func getProcessRunStatus(names []string) (string, error) {
	snapshotHandle, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(snapshotHandle)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	err = windows.Process32First(snapshotHandle, &entry)

	slog.Debug("Iterating over snapshot handle")
	for err == nil {
		processName := syscall.UTF16ToString(entry.ExeFile[:])
		for _, target := range names {
			if processName == target {
				slog.Debug("Found process name")
				return processName, nil
			}
		}
		err = windows.Process32Next(snapshotHandle, &entry)
	}

	slog.Debug("Process not found")
	return "", nil
}

// TickerInterval The interval at which we check running processes
const TickerInterval = 5

// DiscordAppId The discord app id found in the developer dashboard
const DiscordAppId = "1402798177584812113"

// AppNames The process names to search for in running processes
//
// A slice is used since the length is too small to take advantage of a map
var AppNames = []string{
	"Ableton Live 12 Standard.exe",
	"Ableton Live 12 Suite.exe",
}

func main() {
	wasRunning := false
	appName := ""
	ticker := time.NewTicker(TickerInterval * time.Second)
	defer ticker.Stop()

	for {
		<-ticker.C

		discoveredProcessName, err := getProcessRunStatus(AppNames)
		if err != nil {
			slog.Error("Error getting process run", "err", err)
			continue
		}

		if discoveredProcessName != "" && !wasRunning {
			appName = discoveredProcessName

			slog.Debug("Connecting to Discord...")
			err := client.Login(DiscordAppId)
			if err != nil {
				slog.Error("Error logging in", "err", err)
			}
			slog.Debug("Discord connected")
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
			slog.Debug("Disconnecting from Discord...")
			client.Logout()
			slog.Debug("Discord disconnected")
			appName = ""
			wasRunning = false
		}
	}
}
