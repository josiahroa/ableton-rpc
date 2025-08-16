package process

type ProcessDetector interface {
	// Returns a slice of possible process names to search for, e.g. ["Ableton Live 12 Standard.exe", "Ableton Live 12 Suite"]
	GetPossibleProcessNames() []string

	// getProcessRunStatus Searches the processes that are currently running
	// and searches for a matching app name.
	//
	// names: a slice of process names, e.g. ["Ableton Live 12 Standard.exe", "Ableton Live 12 Suite"]
	// Returns the name of the discovered process or an empty string if otherwise
	// Returns an error if there was an issue accessing the process list.
	GetProcessRunStatus(names []string) (string, error)
}

func NewProcessDetector() ProcessDetector {
	return newProcessDetector()
}

