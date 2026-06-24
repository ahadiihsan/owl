// Package obs holds the cross-library observability contract for owl.
//
// This package has zero non-stdlib dependencies. Other libraries (such as
// cardinal) can import these interfaces and be plug-and-play with any owl
// implementation — and vice versa — without either side taking a runtime
// dependency on the other's heavier packages.
package obs

import "context"

// Logger is the structured-logging contract. The shape mirrors log/slog:
// args are alternating key/value pairs.
type Logger interface {
	Debug(ctx context.Context, msg string, args ...any)
	Info(ctx context.Context, msg string, args ...any)
	Warn(ctx context.Context, msg string, args ...any)
	Error(ctx context.Context, msg string, err error, args ...any)
}

// Reporter is the contract for forwarding errors and panics to an external
// error-tracking service (Sentry, Rollbar, Bugsnag, Honeybadger, etc.).
// Implementations live outside owl's core to keep it vendor-neutral.
type Reporter interface {
	ReportError(ctx context.Context, err error)
	ReportPanic(ctx context.Context, recovered any, stack []byte)
}

// BreadcrumbReporter is an optional extension of Reporter. When a registered
// reporter implements this interface, owl's slog adapter will forward log
// lines as breadcrumbs so they appear alongside captured error events.
type BreadcrumbReporter interface {
	Reporter
	Breadcrumb(ctx context.Context, level, msg string, args ...any)
}

// Attribute is a single key/value label attached to a metric sample.
type Attribute struct {
	Key   string
	Value string
}

// Attr is the conventional constructor for an Attribute.
func Attr(k, v string) Attribute {
	return Attribute{Key: k, Value: v}
}

// MetricOption is an opaque option passed when creating a metric instrument.
// Implementations may inspect the underlying type; consumers should not.
type MetricOption func(any)

// Counter is a monotonically increasing instrument.
type Counter interface {
	Inc(ctx context.Context, attrs ...Attribute)
	Add(ctx context.Context, delta float64, attrs ...Attribute)
}

// Histogram records a distribution of values.
type Histogram interface {
	Record(ctx context.Context, value float64, attrs ...Attribute)
}

// Monitor is the factory for metric instruments.
type Monitor interface {
	Counter(name string, opts ...MetricOption) Counter
	Histogram(name string, opts ...MetricOption) Histogram
}
