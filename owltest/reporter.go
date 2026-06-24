package owltest

import (
	"context"
	"sync"
)

// ReportedError captures a ReportError call.
type ReportedError struct {
	Err error
}

// ReportedPanic captures a ReportPanic call.
type ReportedPanic struct {
	Recovered any
	Stack     []byte
}

// ReportedBreadcrumb captures a Breadcrumb call.
type ReportedBreadcrumb struct {
	Level string
	Msg   string
	Args  []any
}

// TestReporter is an in-memory mock that captures every Reporter call.
// It implements owl.BreadcrumbReporter so it can verify the full surface.
type TestReporter struct {
	mu          sync.Mutex
	Errors      []ReportedError
	Panics      []ReportedPanic
	Breadcrumbs []ReportedBreadcrumb
}

// NewReporter creates a new TestReporter.
func NewReporter() *TestReporter {
	return &TestReporter{}
}

func (r *TestReporter) ReportError(_ context.Context, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Errors = append(r.Errors, ReportedError{Err: err})
}

func (r *TestReporter) ReportPanic(_ context.Context, recovered any, stack []byte) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Panics = append(r.Panics, ReportedPanic{Recovered: recovered, Stack: stack})
}

func (r *TestReporter) Breadcrumb(_ context.Context, level, msg string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Breadcrumbs = append(r.Breadcrumbs, ReportedBreadcrumb{Level: level, Msg: msg, Args: args})
}

// Reset clears all captured events.
func (r *TestReporter) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Errors = nil
	r.Panics = nil
	r.Breadcrumbs = nil
}
