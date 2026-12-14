package podcastdata

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Error is an error response from the API.
type Error struct {
	// Status is the HTTP status code.
	Status int
	// Code is the machine-readable error code, e.g. podcast_not_found. New codes may be added.
	Code string
	// Message is the human-readable error message.
	Message string
	// Param is the parameter or body field at fault, on 400 errors.
	Param string
	// Candidates are the matching podcasts, on ambiguous_identifier.
	Candidates []PodcastCandidate
	// Header holds the response headers.
	Header http.Header
}

// Error formats the status, code and message.
func (e *Error) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("podcastdata: %d: %s", e.Status, e.Message)
	}
	return fmt.Sprintf("podcastdata: %d %s: %s", e.Status, e.Code, e.Message)
}

// Type names the kind of error: BadRequestError, AuthenticationError, PermissionDeniedError,
// NotFoundError, ConflictError, RateLimitError, InternalServerError or APIError.
func (e *Error) Type() string {
	switch {
	case e.Status == http.StatusBadRequest:
		return "BadRequestError"
	case e.Status == http.StatusUnauthorized:
		return "AuthenticationError"
	case e.Status == http.StatusForbidden:
		return "PermissionDeniedError"
	case e.Status == http.StatusNotFound:
		return "NotFoundError"
	case e.Status == http.StatusConflict:
		return "ConflictError"
	case e.Status == http.StatusTooManyRequests:
		return "RateLimitError"
	case e.Status >= 500:
		return "InternalServerError"
	default:
		return "APIError"
	}
}

func newError(status int, body []byte, header http.Header) *Error {
	var parsed struct {
		Error struct {
			Code       string             `json:"code"`
			Message    string             `json:"message"`
			Param      string             `json:"param"`
			Candidates []PodcastCandidate `json:"candidates"`
		} `json:"error"`
	}
	err := &Error{Status: status, Header: header, Message: fmt.Sprintf("HTTP %d", status)}
	if json.Unmarshal(body, &parsed) == nil {
		err.Code = parsed.Error.Code
		err.Param = parsed.Error.Param
		err.Candidates = parsed.Error.Candidates
		if parsed.Error.Message != "" {
			err.Message = parsed.Error.Message
		}
	}
	return err
}

// APIConnectionError means the API could not be reached.
type APIConnectionError struct {
	Err error
}

// Error describes the connection failure.
func (e *APIConnectionError) Error() string {
	return fmt.Sprintf("podcastdata: could not connect to the PodcastDataAPI: %v", e.Err)
}

// Unwrap returns the underlying network error.
func (e *APIConnectionError) Unwrap() error { return e.Err }

// APITimeoutError means a request attempt timed out. errors.As also matches it as an *APIConnectionError.
type APITimeoutError struct {
	Err error
}

// Error reports the timeout.
func (e *APITimeoutError) Error() string { return "podcastdata: the request timed out" }

// Unwrap returns an *APIConnectionError wrapping the underlying error, so errors.As matches both.
func (e *APITimeoutError) Unwrap() error { return &APIConnectionError{Err: e.Err} }
