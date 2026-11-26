package handlers

import (
	"context"
	"encoding/json"
	"errors"

	api "backend/internal/http_adapter/router/generated"
	"backend/internal/model"
	"backend/internal/service"
)

type coreResponse[T any] interface {
	Decode([]byte) T
}

type jsonCoreResponse[T any] struct {
	decode  func([]byte) (T, error)
	invalid T
}

func (r jsonCoreResponse[T]) Decode(data []byte) T {
	result, err := r.decode(data)
	if err != nil {
		return r.invalid
	}
	return result
}

type fixedCoreResponse[T any] struct {
	value T
}

func (r fixedCoreResponse[T]) Decode([]byte) T {
	return r.value
}

func decodeCoreResponse[T any](status int, data []byte, responses map[int]coreResponse[T], unexpected T) T {
	response, ok := responses[status]
	if !ok {
		return unexpected
	}
	return response.Decode(data)
}

type generationResultSaver interface {
	SaveGenerationResult(context.Context, model.GenerationJob) error
}

type savedJobResponse struct {
	ctx   context.Context
	saver generationResultSaver
	id    string
}

func (r savedJobResponse) Decode(data []byte) api.GetGenerationJobRes {
	var result api.JobState
	if err := json.Unmarshal(data, &result); err != nil {
		return &api.GetGenerationJobBadGateway{Code: "502", Message: "invalid job response from core"}
	}
	var job model.GenerationJob
	if err := json.Unmarshal(data, &job); err != nil || job.ID != r.id || job.Status == "" {
		return &api.GetGenerationJobBadGateway{Code: "502", Message: "invalid job response from core"}
	}
	if err := r.saver.SaveGenerationResult(r.ctx, job); err != nil {
		if errors.Is(err, service.ErrInvalidGenerationResult) {
			return &api.GetGenerationJobBadGateway{Code: "502", Message: "invalid schedule response from core"}
		}
		return &api.GetGenerationJobInternalServerError{Code: "500", Message: "error saving schedule"}
	}
	return &result
}
