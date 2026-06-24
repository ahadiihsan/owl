package owl

import "sync/atomic"

var (
	globalLogger   atomic.Value // Stores loggerHolder
	globalMonitor  atomic.Value // Stores monitorHolder
	globalReporter atomic.Value // Stores reporterHolder
)

type loggerHolder struct {
	l Logger
}

type monitorHolder struct {
	m Monitor
}

type reporterHolder struct {
	r Reporter
}

func init() {
	globalLogger.Store(loggerHolder{l: NoOpLogger{}})
	globalMonitor.Store(monitorHolder{m: NoOpMonitor{}})
	globalReporter.Store(reporterHolder{r: NoOpReporter{}})
}

// SetLogger sets the global logger instance.
func SetLogger(l Logger) {
	if l != nil {
		globalLogger.Store(loggerHolder{l: l})
	}
}

// GetLogger returns the global logger instance.
func GetLogger() Logger {
	return globalLogger.Load().(loggerHolder).l
}

// SetMonitor sets the global monitor instance.
func SetMonitor(m Monitor) {
	if m != nil {
		globalMonitor.Store(monitorHolder{m: m})
	}
}

// GetMonitor returns the global monitor instance.
func GetMonitor() Monitor {
	return globalMonitor.Load().(monitorHolder).m
}

// SetReporter sets the global error reporter. Pass nil to retain the current
// reporter. To disable reporting, set NoOpReporter{} explicitly.
func SetReporter(r Reporter) {
	if r != nil {
		globalReporter.Store(reporterHolder{r: r})
	}
}

// GetReporter returns the global error reporter instance. Always non-nil; the
// default is NoOpReporter{}.
func GetReporter() Reporter {
	return globalReporter.Load().(reporterHolder).r
}
