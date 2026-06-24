// Example: plugging a custom error reporter into owl.
//
// This file shows the exact integration shape a real Sentry / Rollbar /
// Bugsnag adapter would take. The reporter here just prints to stdout so the
// example has no third-party dependencies; in a real adapter, the bodies of
// ReportError / ReportPanic / Breadcrumb call into the vendor SDK.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/ahadiihsan/owl"
	"github.com/ahadiihsan/owl/logs"
	"github.com/ahadiihsan/owl/middleware"
)

// stdoutReporter mimics the structure of a Sentry adapter.
//
// Real Sentry equivalent (illustrative):
//
//	func (r sentryReporter) ReportError(ctx context.Context, err error) {
//	    sentry.GetHubFromContext(ctx).CaptureException(err)
//	}
//	func (r sentryReporter) ReportPanic(ctx context.Context, rec any, stack []byte) {
//	    sentry.CurrentHub().Recover(rec)
//	}
//	func (r sentryReporter) Breadcrumb(ctx context.Context, level, msg string, args ...any) {
//	    sentry.GetHubFromContext(ctx).AddBreadcrumb(&sentry.Breadcrumb{
//	        Level: sentry.Level(level), Message: msg,
//	    }, nil)
//	}
type stdoutReporter struct{}

func (stdoutReporter) ReportError(_ context.Context, err error) {
	fmt.Fprintf(os.Stdout, "[reporter] error: %v\n", err)
}

func (stdoutReporter) ReportPanic(_ context.Context, recovered any, stack []byte) {
	fmt.Fprintf(os.Stdout, "[reporter] panic: %v\nstack: %s\n", recovered, stack)
}

// Breadcrumb is optional. Implementing it opts this reporter into receiving
// log lines from owl's slog adapter as breadcrumbs.
func (stdoutReporter) Breadcrumb(_ context.Context, level, msg string, args ...any) {
	fmt.Fprintf(os.Stdout, "[reporter] breadcrumb %s: %s %v\n", level, msg, args)
}

func main() {
	// 1. Register the reporter globally. From this point on:
	//    - owl.Go panics → ReportPanic
	//    - HTTP/gRPC middleware errors → ReportError
	//    - HTTP/gRPC middleware panics → ReportPanic
	owl.SetReporter(stdoutReporter{})

	// 2. Logger fans out to breadcrumbs automatically because stdoutReporter
	//    implements BreadcrumbReporter. Set the threshold to control which
	//    levels become breadcrumbs (default LevelInfo).
	logger := logs.NewSlogAdapter(nil,
		logs.WithReporterMinLevel(slog.LevelWarn),
	)
	owl.SetLogger(logger)

	// 3. Middleware picks up the global reporter automatically. To override
	//    per-factory (e.g. different reporter per service), pass:
	//        middleware.WithHTTPReporter(otherReporter)
	factory := middleware.NewHTTPFactory(logger, owl.NoOpMonitor{})

	mux := http.NewServeMux()
	mux.Handle("/ok", factory.Wrap(func(w http.ResponseWriter, r *http.Request) error {
		logger.Info(r.Context(), "handling /ok")  // filtered: below Warn
		logger.Warn(r.Context(), "slow upstream") // breadcrumb
		w.Write([]byte("ok"))
		return nil
	}))
	mux.Handle("/fail", factory.Wrap(func(w http.ResponseWriter, r *http.Request) error {
		return owl.Problem(owl.Internal,
			owl.WithMsg("db unreachable"),
			owl.WithSafeMsg("Service unavailable"),
		)
	}))
	mux.Handle("/boom", factory.Wrap(func(w http.ResponseWriter, r *http.Request) error {
		panic("something exploded")
	}))

	// 4. Background work — panics here are also forwarded to the reporter.
	owl.Go(context.Background(), func(ctx context.Context) {
		panic("background-boom")
	})

	logger.Warn(context.Background(), "server listening", "addr", ":8081")
	if err := http.ListenAndServe(":8081", mux); err != nil {
		logger.Error(context.Background(), "server failed", err)
		os.Exit(1)
	}
}
