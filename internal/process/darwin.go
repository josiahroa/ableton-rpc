//go:build darwin

package process

import (
	"log/slog"
	"os/exec"
	"strings"
)

var PossibleProcessNames = []string{
	"/Applications/Ableton Live 12 Standard.app/Contents/MacOS/Live",
	"/Applications/Ableton Live 12 Suite.app/Contents/MacOS/Live",
}

type DarwinProcessDetector struct {}

func newProcessDetector() ProcessDetector {
	return &DarwinProcessDetector{}
}

func (p *DarwinProcessDetector) GetPossibleProcessNames() []string {
	return PossibleProcessNames
}

func (p *DarwinProcessDetector) GetProcessRunStatus(names []string) (string, error) {
	cmd := exec.Command("ps", "-ax", "-o", "comm=")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}

	processes := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, process := range processes {
		process = strings.TrimSpace(process)
		if process == "" {
			continue
		}

		for _, target := range names {
			if process == target {
				slog.Info("Found process name")
				return target, nil
			}
		}
	}
	
	slog.Info("Process not found")
	return "", nil
}