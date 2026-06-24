package owl

import "github.com/ahadiihsan/owl/obs"

// Noop implementations are owned by obs. These aliases keep owl's public
// API stable for existing callers.
type (
	NoOpLogger    = obs.NoOpLogger
	NoOpMonitor   = obs.NoOpMonitor
	NoOpCounter   = obs.NoOpCounter
	NoOpHistogram = obs.NoOpHistogram
	NoOpReporter  = obs.NoOpReporter
)
