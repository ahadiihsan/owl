package obs

import "context"

// NoOpLogger discards every call.
type NoOpLogger struct{}

func (NoOpLogger) Debug(context.Context, string, ...any)        {}
func (NoOpLogger) Info(context.Context, string, ...any)         {}
func (NoOpLogger) Warn(context.Context, string, ...any)         {}
func (NoOpLogger) Error(context.Context, string, error, ...any) {}

// NoOpMonitor returns no-op instruments.
type NoOpMonitor struct{}

func (NoOpMonitor) Counter(string, ...MetricOption) Counter     { return NoOpCounter{} }
func (NoOpMonitor) Histogram(string, ...MetricOption) Histogram { return NoOpHistogram{} }

type NoOpCounter struct{}

func (NoOpCounter) Inc(context.Context, ...Attribute)          {}
func (NoOpCounter) Add(context.Context, float64, ...Attribute) {}

type NoOpHistogram struct{}

func (NoOpHistogram) Record(context.Context, float64, ...Attribute) {}

// NoOpReporter discards every error and panic report.
type NoOpReporter struct{}

func (NoOpReporter) ReportError(context.Context, error)        {}
func (NoOpReporter) ReportPanic(context.Context, any, []byte)  {}
