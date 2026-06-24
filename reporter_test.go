package owl_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/ahadiihsan/owl"
	"github.com/ahadiihsan/owl/owltest"
)

func TestReporter_GlobalDefaultIsNoOp(t *testing.T) {
	// init() must always produce a non-nil reporter.
	r := owl.GetReporter()
	if r == nil {
		t.Fatal("global reporter is nil; expected NoOpReporter")
	}
	// NoOp must absorb all calls without panicking.
	r.ReportError(context.Background(), errors.New("boom"))
	r.ReportPanic(context.Background(), "boom", nil)
}

func TestReporter_SetReporterNilIsIgnored(t *testing.T) {
	prev := owl.GetReporter()
	t.Cleanup(func() { owl.SetReporter(prev) })

	custom := owltest.NewReporter()
	owl.SetReporter(custom)
	owl.SetReporter(nil) // must NOT clear

	if got := owl.GetReporter(); got != custom {
		t.Errorf("nil SetReporter cleared previous value")
	}
}

func TestGo_PanicReportedToReporter(t *testing.T) {
	prev := owl.GetReporter()
	t.Cleanup(func() { owl.SetReporter(prev) })

	rep := owltest.NewReporter()
	owl.SetReporter(rep)

	var wg sync.WaitGroup
	wg.Add(1)
	owl.SetPanicHandler(func(ctx context.Context, r any) {
		defer wg.Done()
	})
	t.Cleanup(func() { owl.SetPanicHandler(nil) })

	owl.Go(context.Background(), func(ctx context.Context) {
		panic("kaboom")
	})

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("panic handler never fired")
	}

	if len(rep.Panics) != 1 {
		t.Fatalf("expected 1 reported panic, got %d", len(rep.Panics))
	}
	if rep.Panics[0].Recovered != "kaboom" {
		t.Errorf("unexpected recovered value: %v", rep.Panics[0].Recovered)
	}
	if len(rep.Panics[0].Stack) == 0 {
		t.Errorf("expected non-empty stack trace")
	}
}
