package handlers

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"backend/internal/config"
	api "backend/internal/http_adapter/router/generated"
	"backend/internal/model"
	"backend/internal/service"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type generationStub struct{ service.Generation }

func (generationStub) GetGenerationRequest(context.Context) (model.GenerationRequest, error) {
	return model.GenerationRequest{}, nil
}

func TestCoreJobRequests(t *testing.T) {
	for _, tc := range []struct{ operation, method, path string }{
		{"create", "POST", "/jobs"}, {"get", "GET", "/jobs/123"}, {"cancel", "POST", "/jobs/123/cancel"},
	} {
		t.Run(tc.operation, func(t *testing.T) {
			h, err := New(&service.Service{Generation: generationStub{}}, config.Core{BaseURL: "http://core"})
			if err != nil {
				t.Fatal(err)
			}
			called := false
			h.httpClient.Transport = transportFunc(func(r *http.Request) (*http.Response, error) {
				called = true
				if r.Method != tc.method || r.URL.Path != tc.path || r.Header.Get("Accept") != "application/json" {
					t.Fatalf("unexpected request: %s %s %v", r.Method, r.URL, r.Header)
				}
				if tc.operation == "create" {
					if r.Body == nil || r.Header.Get("Content-Type") != "application/json" {
						t.Fatal("missing JSON payload")
					}
					data, err := io.ReadAll(r.Body)
					if err != nil || !strings.Contains(string(data), `"classrooms"`) {
						t.Fatalf("invalid payload: %s, %v", data, err)
					}
				} else if r.Body != nil || r.Header.Get("Content-Type") != "" {
					t.Fatal("unexpected payload")
				}
				return &http.Response{StatusCode: 404, Body: io.NopCloser(strings.NewReader("")), Header: make(http.Header)}, nil
			})
			switch tc.operation {
			case "create":
				_, err = h.CreateGenerationJob(t.Context())
			case "get":
				_, err = h.GetGenerationJob(t.Context(), api.GetGenerationJobParams{JobID: "123"})
			case "cancel":
				_, err = h.CancelGenerationJob(t.Context(), api.CancelGenerationJobParams{JobID: "123"})
			}
			if err != nil || !called {
				t.Fatalf("called = %t, err = %v", called, err)
			}
		})
	}
}

func TestCoreBaseURL(t *testing.T) {
	for _, tc := range []struct {
		url   string
		valid bool
	}{
		{"https://core/api", true}, {"http:///api", false}, {"http://user@core", false},
		{"http://core?q=1", false}, {"http://core/#part", false},
	} {
		_, err := New(nil, config.Core{BaseURL: tc.url})
		if (err == nil) != tc.valid {
			t.Errorf("URL %s: %v", tc.url, err)
		}
	}
}

func (generationStub) SaveGenerationResult(context.Context, model.GenerationJob) error {
	return nil
}

type resultSaverStub struct {
	job model.GenerationJob
	err error
}

func (s *resultSaverStub) SaveGenerationResult(_ context.Context, job model.GenerationJob) error {
	s.job = job
	return s.err
}

func TestSavedJobResponse(t *testing.T) {
	data := []byte(`{
		"id":"123", "status":"done", "cancel_requested":false,
		"created_at":"2026-11-20T12:00:00Z", "started_at":"2026-11-20T12:00:00Z",
		"finished_at":"2026-11-20T12:01:00Z", "error":null,
		"progress_placed":0, "progress_total":0, "result":[]
	}`)
	for _, tc := range []struct {
		name string
		err  error
		want api.GetGenerationJobRes
	}{
		{"success", nil, &api.JobState{}},
		{"invalid result", service.ErrInvalidGenerationResult, &api.GetGenerationJobBadGateway{}},
		{"storage failure", errors.New("storage failure"), &api.GetGenerationJobInternalServerError{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			saver := &resultSaverStub{err: tc.err}
			response := savedJobResponse{ctx: t.Context(), saver: saver, id: "123"}
			got := response.Decode(data)
			if saver.job.ID != "123" || saver.job.Status != model.GenerationJobDone {
				t.Fatalf("unexpected job passed to saver: %+v", saver.job)
			}
			if reflect.TypeOf(got) != reflect.TypeOf(tc.want) {
				t.Fatalf("got %T, want %T", got, tc.want)
			}
		})
	}
}

func TestGenerationResponseDispatch(t *testing.T) {
	for _, tc := range []struct {
		operation      string
		status         int
		body, response string
	}{
		{"create", 202, `{"job_id":"123"}`, "JobCreated"},
		{"create", 202, `{}`, "CreateGenerationJobBadGateway"},
		{"create", 202, `[]`, "CreateGenerationJobBadGateway"},
		{"create", 422, `{"issues":[]}`, "ValidationIssues"},
		{"create", 422, `[]`, "CreateGenerationJobBadGateway"},
		{"create", 500, `{}`, "CreateGenerationJobBadGateway"},
		{"get", 200, `{"cancel_requested":false,"created_at":"2026-11-20T12:00:00Z","error":null,"finished_at":null,"id":"123","progress_placed":0,"progress_total":1,"result":[],"started_at":null,"status":"running"}`, "JobState"},
		{"get", 200, `{"id":"other","status":"running"}`, "GetGenerationJobBadGateway"},
		{"get", 200, `{}`, "GetGenerationJobBadGateway"},
		{"get", 200, `[]`, "GetGenerationJobBadGateway"},
		{"get", 404, "", "GetGenerationJobNotFound"},
		{"get", 422, `{}`, "HTTPValidationError"},
		{"get", 422, `[]`, "GetGenerationJobBadGateway"},
		{"get", 500, `{}`, "GetGenerationJobBadGateway"},
		{"cancel", 200, `{"cancel_requested":false,"created_at":"2026-11-20T12:00:00Z","error":null,"finished_at":null,"id":"123","progress_placed":0,"progress_total":1,"result":[],"started_at":null,"status":"running"}`, "JobState"},
		{"cancel", 200, `[]`, "CancelGenerationJobBadGateway"},
		{"cancel", 404, "", "CancelGenerationJobNotFound"},
		{"cancel", 422, `{}`, "HTTPValidationError"},
		{"cancel", 422, `[]`, "CancelGenerationJobBadGateway"},
		{"cancel", 500, `{}`, "CancelGenerationJobBadGateway"},
	} {
		h, err := New(&service.Service{Generation: generationStub{}}, config.Core{BaseURL: "http://core"})
		if err != nil {
			t.Fatal(err)
		}
		h.httpClient.Transport = transportFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
		})
		var result any
		switch tc.operation {
		case "create":
			result, err = h.CreateGenerationJob(t.Context())
		case "get":
			result, err = h.GetGenerationJob(t.Context(), api.GetGenerationJobParams{JobID: "123"})
		case "cancel":
			result, err = h.CancelGenerationJob(t.Context(), api.CancelGenerationJobParams{JobID: "123"})
		}
		if err != nil || fmt.Sprintf("%T", result) != "*generated."+tc.response {
			t.Errorf("%s %d %s: result %T, error %v", tc.operation, tc.status, tc.body, result, err)
		}
	}
}
