package logs_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/ahadiihsan/owl"
	"github.com/ahadiihsan/owl/logs"
	"github.com/ahadiihsan/owl/owltest"
)

func TestSlogAdapter_BreadcrumbFanout_DefaultLevelInfo(t *testing.T) {
	prev := owl.GetReporter()
	t.Cleanup(func() { owl.SetReporter(prev) })

	rep := owltest.NewReporter()
	owl.SetReporter(rep)

	adapter := logs.NewSlogAdapter(nil)
	ctx := context.Background()

	adapter.Debug(ctx, "debug-line") // filtered
	adapter.Info(ctx, "info-line")
	adapter.Warn(ctx, "warn-line")
	adapter.Error(ctx, "error-line", nil)

	if len(rep.Breadcrumbs) != 3 {
		t.Fatalf("expected 3 breadcrumbs (info+warn+error, debug filtered), got %d", len(rep.Breadcrumbs))
	}
}

func TestSlogAdapter_BreadcrumbFanout_AllLevels(t *testing.T) {
	prev := owl.GetReporter()
	t.Cleanup(func() { owl.SetReporter(prev) })

	rep := owltest.NewReporter()
	owl.SetReporter(rep)

	adapter := logs.NewSlogAdapter(nil, logs.WithReporterMinLevel(slog.LevelDebug))
	ctx := context.Background()

	adapter.Debug(ctx, "debug-line")
	adapter.Info(ctx, "info-line")
	adapter.Warn(ctx, "warn-line")
	adapter.Error(ctx, "error-line", nil)

	if len(rep.Breadcrumbs) != 4 {
		t.Fatalf("expected 4 breadcrumbs when min level is Debug, got %d", len(rep.Breadcrumbs))
	}
}

func TestSlogAdapter_BreadcrumbMinLevel(t *testing.T) {
	prev := owl.GetReporter()
	t.Cleanup(func() { owl.SetReporter(prev) })

	rep := owltest.NewReporter()
	owl.SetReporter(rep)

	adapter := logs.NewSlogAdapter(nil, logs.WithReporterMinLevel(slog.LevelWarn))
	ctx := context.Background()

	adapter.Debug(ctx, "debug-line")
	adapter.Info(ctx, "info-line")
	adapter.Warn(ctx, "warn-line")
	adapter.Error(ctx, "error-line", nil)

	if len(rep.Breadcrumbs) != 2 {
		t.Fatalf("expected 2 breadcrumbs (warn+error), got %d: %v", len(rep.Breadcrumbs), rep.Breadcrumbs)
	}
	for _, b := range rep.Breadcrumbs {
		if b.Level != "WARN" && b.Level != "ERROR" {
			t.Errorf("unexpected breadcrumb level %q", b.Level)
		}
	}
}

// nonBreadcrumbReporter implements only Reporter, not BreadcrumbReporter.
type nonBreadcrumbReporter struct{ owl.NoOpReporter }

func TestSlogAdapter_NoBreadcrumbWhenReporterDoesNotImplement(t *testing.T) {
	prev := owl.GetReporter()
	t.Cleanup(func() { owl.SetReporter(prev) })

	owl.SetReporter(nonBreadcrumbReporter{})

	// Should not panic and should not call any breadcrumb method.
	adapter := logs.NewSlogAdapter(nil)
	adapter.Info(context.Background(), "no-breadcrumb-here")
}
