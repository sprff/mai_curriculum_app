package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	api "backend/internal/http_adapter/router/generated"
	"backend/internal/model"
	"backend/internal/service"
)

func (h *Handler) CreateGenerationJob(ctx context.Context) (api.CreateGenerationJobRes, error) {
	request, err := h.services.GetGenerationRequest(ctx)
	if err != nil {
		return &api.CreateGenerationJobInternalServerError{Code: "500", Message: "error loading generation data"}, nil
	}

	status, data, err := h.requestCore(ctx, http.MethodPost, "/jobs", request)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &api.CreateGenerationJobGatewayTimeout{Code: "504", Message: "core request timed out"}, nil
		}
		return &api.CreateGenerationJobBadGateway{Code: "502", Message: "error communicating with core"}, nil
	}

	switch status {
	case http.StatusAccepted:
		var result api.JobCreated
		if err := json.Unmarshal(data, &result); err != nil || result.JobID == "" {
			return &api.CreateGenerationJobBadGateway{Code: "502", Message: "invalid job response from core"}, nil
		}
		return &result, nil
	case http.StatusUnprocessableEntity:
		var result api.ValidationIssues
		if err := json.Unmarshal(data, &result); err != nil {
			return &api.CreateGenerationJobBadGateway{Code: "502", Message: "invalid validation response from core"}, nil
		}
		return &result, nil
	default:
		return &api.CreateGenerationJobBadGateway{Code: "502", Message: "unexpected response from core"}, nil
	}
}

func (h *Handler) GetGenerationJob(ctx context.Context, params api.GetGenerationJobParams) (api.GetGenerationJobRes, error) {
	id := params.JobID
	if strings.TrimSpace(id) == "" || id == "." || id == ".." {
		return &api.GetGenerationJobBadRequest{Code: "400", Message: "invalid job ID"}, nil
	}

	status, data, err := h.requestCore(ctx, http.MethodGet, "/jobs/"+url.PathEscape(id), nil)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &api.GetGenerationJobGatewayTimeout{Code: "504", Message: "core request timed out"}, nil
		}
		return &api.GetGenerationJobBadGateway{Code: "502", Message: "error communicating with core"}, nil
	}

	switch status {
	case http.StatusOK:
		var result api.JobState
		if err := json.Unmarshal(data, &result); err != nil {
			return &api.GetGenerationJobBadGateway{Code: "502", Message: "invalid job response from core"}, nil
		}
		var job model.GenerationJob
		if err := json.Unmarshal(data, &job); err != nil || job.ID != id || job.Status == "" {
			return &api.GetGenerationJobBadGateway{Code: "502", Message: "invalid job response from core"}, nil
		}
		if err := h.services.SaveGenerationResult(ctx, job); err != nil {
			if errors.Is(err, service.ErrInvalidGenerationResult) {
				return &api.GetGenerationJobBadGateway{Code: "502", Message: "invalid schedule response from core"}, nil
			}
			return &api.GetGenerationJobInternalServerError{Code: "500", Message: "error saving schedule"}, nil
		}
		return &result, nil
	case http.StatusNotFound:
		return &api.GetGenerationJobNotFound{}, nil
	case http.StatusUnprocessableEntity:
		var result api.HTTPValidationError
		if err := json.Unmarshal(data, &result); err != nil {
			return &api.GetGenerationJobBadGateway{Code: "502", Message: "invalid validation response from core"}, nil
		}
		return &result, nil
	default:
		return &api.GetGenerationJobBadGateway{Code: "502", Message: "unexpected response from core"}, nil
	}
}

func (h *Handler) CancelGenerationJob(ctx context.Context, params api.CancelGenerationJobParams) (api.CancelGenerationJobRes, error) {
	id := params.JobID
	if strings.TrimSpace(id) == "" || id == "." || id == ".." {
		return &api.CancelGenerationJobBadRequest{Code: "400", Message: "invalid job ID"}, nil
	}

	status, data, err := h.requestCore(ctx, http.MethodPost, "/jobs/"+url.PathEscape(id)+"/cancel", nil)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return &api.CancelGenerationJobGatewayTimeout{Code: "504", Message: "core request timed out"}, nil
		}
		return &api.CancelGenerationJobBadGateway{Code: "502", Message: "error communicating with core"}, nil
	}

	switch status {
	case http.StatusOK:
		var result api.JobState
		if err := json.Unmarshal(data, &result); err != nil {
			return &api.CancelGenerationJobBadGateway{Code: "502", Message: "invalid job response from core"}, nil
		}
		return &result, nil
	case http.StatusNotFound:
		return &api.CancelGenerationJobNotFound{}, nil
	case http.StatusUnprocessableEntity:
		var result api.HTTPValidationError
		if err := json.Unmarshal(data, &result); err != nil {
			return &api.CancelGenerationJobBadGateway{Code: "502", Message: "invalid validation response from core"}, nil
		}
		return &result, nil
	default:
		return &api.CancelGenerationJobBadGateway{Code: "502", Message: "unexpected response from core"}, nil
	}
}

func (h *Handler) requestCore(ctx context.Context, method, path string, payload any) (int, json.RawMessage, error) {
	var body io.Reader

	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return 0, nil, fmt.Errorf("encode core request: %w", err)
		}

		body = bytes.NewReader(data)
	}

	request, err := http.NewRequestWithContext(ctx, method, h.coreURL+path, body)
	if err != nil {
		return 0, nil, fmt.Errorf("build core request: %w", err)
	}

	request.Header.Set("Accept", "application/json")

	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	response, err := h.httpClient.Do(request)
	if err != nil {
		return 0, nil, fmt.Errorf("call core: %w", err)
	}
	defer response.Body.Close()

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, nil, fmt.Errorf("read core response: %w", err)
	}

	if len(data) == 0 && response.StatusCode == http.StatusNotFound {
		return response.StatusCode, nil, nil
	}

	if !json.Valid(data) {
		return 0, nil, errors.New("invalid JSON response from core")
	}

	return response.StatusCode, data, nil
}
