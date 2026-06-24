package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ahadiihsan/owl"
	"github.com/ahadiihsan/owl/owltest"
	"google.golang.org/grpc"
)

func TestHTTPFactory_ReportsErrorAndPanic(t *testing.T) {
	rep := owltest.NewReporter()
	f := NewHTTPFactory(owl.NoOpLogger{}, owl.NoOpMonitor{}, WithHTTPReporter(rep))

	h := f.Wrap(func(w http.ResponseWriter, r *http.Request) error {
		switch r.URL.Path {
		case "/err":
			return errors.New("fail")
		case "/owl":
			return owl.Problem(owl.CodeInvalid, owl.WithMsg("bad"))
		case "/panic":
			panic("kaboom")
		}
		return nil
	})

	for _, p := range []string{"/err", "/owl"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", p, nil))
	}
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/panic", nil))

	if len(rep.Errors) != 2 {
		t.Errorf("expected 2 reported errors (one plain, one owl), got %d", len(rep.Errors))
	}
	if len(rep.Panics) != 1 {
		t.Errorf("expected 1 reported panic, got %d", len(rep.Panics))
	}
	if len(rep.Panics) > 0 && rep.Panics[0].Recovered != "kaboom" {
		t.Errorf("unexpected panic value: %v", rep.Panics[0].Recovered)
	}
}

func TestHTTPFactory_ReporterFallsBackToGlobal(t *testing.T) {
	prev := owl.GetReporter()
	t.Cleanup(func() { owl.SetReporter(prev) })

	rep := owltest.NewReporter()
	owl.SetReporter(rep)

	f := NewHTTPFactory(owl.NoOpLogger{}, owl.NoOpMonitor{}) // no WithHTTPReporter
	h := f.Wrap(func(w http.ResponseWriter, r *http.Request) error {
		return errors.New("oops")
	})
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))

	if len(rep.Errors) != 1 {
		t.Errorf("expected global reporter to receive 1 error, got %d", len(rep.Errors))
	}
}

func TestGRPCFactory_ReportsError(t *testing.T) {
	rep := owltest.NewReporter()
	f := NewGRPCFactory(owl.NoOpLogger{}, owl.NoOpMonitor{}, WithGRPCReporter(rep))

	interceptor := f.UnaryServerInterceptor()
	_, _ = interceptor(
		context.Background(),
		nil,
		&grpc.UnaryServerInfo{FullMethod: "/svc/Method"},
		func(ctx context.Context, req any) (any, error) {
			return nil, owl.Problem(owl.CodeInternal, owl.WithMsg("db down"))
		},
	)

	if len(rep.Errors) != 1 {
		t.Fatalf("expected 1 reported error, got %d", len(rep.Errors))
	}
}
