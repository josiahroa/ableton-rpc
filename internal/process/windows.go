//go:build windows

package process

import (
	"log/slog"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var PossibleProcessNames = []string{
	"Ableton Live 12 Standard.exe",
	"Ableton Live 12 Suite.exe",
}

type WindowsProcessDetector struct {}

func (p *WindowsProcessDetector) GetPossibleProcessNames() []string {
	return PossibleProcessNames
}

func newProcessDetector() ProcessDetector {
	return &WindowsProcessDetector{}
}

func (p *WindowsProcessDetector) GetProcessRunStatus(names []string) (string, error) {
	snapshotHandle, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(snapshotHandle)

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	err = windows.Process32First(snapshotHandle, &entry)

	slog.Info("Iterating over snapshot handle")
	for err == nil {
		processName := syscall.UTF16ToString(entry.ExeFile[:])
		for _, target := range names {
			if processName == target {
				slog.Info("Found process name")
				return processName, nil
			}
		}
		err = windows.Process32Next(snapshotHandle, &entry)
	}

	slog.Info("Process not found")
	return "", nil
}