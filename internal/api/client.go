package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
)

const (
	// DefaultBaseURL is the default Hevy API base URL
	DefaultBaseURL = "https://api.hevyapp.com/v1"

	// DefaultTimeout is the default request timeout. A read that is sent again
	// (see readRetry) has to finish within it too.
	DefaultTimeout = 30 * time.Second

	// UserAgent is the user agent string for API requests
	UserAgent = "hevycli/1.0"
)

// Client represents the Hevy API client
type Client struct {
	baseURL    string
	apiKey     string
	timeout    time.Duration
	httpClient *resty.Client
}

// ClientOption is a function that configures the client
type ClientOption func(*Client)

// NewClient creates a new Hevy API client
func NewClient(apiKey string, opts ...ClientOption) *Client {
	c := &Client{
		baseURL: DefaultBaseURL,
		apiKey:  apiKey,
		timeout: DefaultTimeout,
	}

	for _, opt := range opts {
		opt(c)
	}

	c.httpClient = resty.New().
		SetBaseURL(c.baseURL).
		SetHeader("api-key", c.apiKey).
		SetHeader("User-Agent", UserAgent).
		SetHeader("Content-Type", "application/json").
		SetHeader("Accept", "application/json").
		SetTimeout(c.timeout).
		SetJSONUnmarshaler(unmarshalJSON)
	// The first try gets a third of the timeout, so the second, which is the
	// last, has the larger part left.
	c.httpClient.SetTransport(&readRetry{
		base: c.httpClient.GetClient().Transport.(*http.Transport), // what resty.New sets
		wait: c.timeout / 3,
	})

	return c
}

// WithBaseURL sets a custom base URL
func WithBaseURL(url string) ClientOption {
	return func(c *Client) {
		c.baseURL = url
	}
}

// WithTimeout sets a custom timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.timeout = timeout
	}
}

// ValidateAuth tests if the API key is valid by calling /workouts endpoint
func (c *Client) ValidateAuth() error {
	var result WorkoutsResponse
	resp, err := c.httpClient.R().
		SetQueryParams(map[string]string{
			"page":     "1",
			"pageSize": "1",
		}).
		SetResult(&result).
		Get("/workouts")

	if err != nil {
		return requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	// Such a reply did not come from the Hevy API and proves nothing about the key.
	if result.Workouts == nil {
		return requestError(&decodeError{errors.New("response is not a JSON workouts page")})
	}

	return nil
}

// GetWorkouts fetches workouts with pagination
func (c *Client) GetWorkouts(page, pageSize int) (*WorkoutsResponse, error) {
	var result WorkoutsResponse
	resp, err := c.httpClient.R().
		SetQueryParams(map[string]string{
			"page":     fmt.Sprintf("%d", page),
			"pageSize": fmt.Sprintf("%d", pageSize),
		}).
		SetResult(&result).
		Get("/workouts")

	if err != nil {
		return nil, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not marked as JSON is not decoded at all, so UnmarshalJSON
	// never ran. An empty account has an empty list, not a missing one.
	if result.Workouts == nil {
		return nil, requestError(&decodeError{errors.New("response is not a JSON workouts page")})
	}

	return &result, nil
}

// GetWorkout fetches a single workout by ID
func (c *Client) GetWorkout(id string) (*Workout, error) {
	var result Workout
	resp, err := c.httpClient.R().
		SetResult(&result).
		Get("/workouts/" + url.PathEscape(id))

	if err != nil {
		return nil, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// The API returns the bare workout. Without an ID, the body was something else.
	if result.ID == "" {
		return nil, requestError(&decodeError{errors.New(`response has no workout "id"`)})
	}

	return &result, nil
}

// GetWorkoutCount fetches the total number of workouts
func (c *Client) GetWorkoutCount() (int, error) {
	var result WorkoutCountResponse
	resp, err := c.httpClient.R().
		SetResult(&result).
		Get("/workouts/count")

	if err != nil {
		return 0, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return 0, err
	}

	// Without a count, the body was something else. A count of 0 is valid.
	if result.WorkoutCount == nil {
		return 0, requestError(&decodeError{errors.New(`response has no "workout_count"`)})
	}

	return *result.WorkoutCount, nil
}

// GetRoutines fetches all routines
func (c *Client) GetRoutines(page, pageSize int) (*RoutinesResponse, error) {
	var result RoutinesResponse
	resp, err := c.httpClient.R().
		SetQueryParams(map[string]string{
			"page":     fmt.Sprintf("%d", page),
			"pageSize": fmt.Sprintf("%d", pageSize),
		}).
		SetResult(&result).
		Get("/routines")

	if err != nil {
		return nil, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not marked as JSON is not decoded at all, so UnmarshalJSON
	// never ran. An empty account has an empty list, not a missing one.
	if result.Routines == nil {
		return nil, requestError(&decodeError{errors.New("response is not a JSON routines page")})
	}

	return &result, nil
}

// GetRoutine fetches a single routine by ID
func (c *Client) GetRoutine(id string) (*Routine, error) {
	var result struct {
		Routine Routine `json:"routine"`
	}
	resp, err := c.httpClient.R().
		SetResult(&result).
		Get("/routines/" + url.PathEscape(id))

	if err != nil {
		return nil, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// The API returns {"routine": {...}}. Without an ID, the body was something else.
	if result.Routine.ID == "" {
		return nil, requestError(&decodeError{errors.New(`response has no routine "id"`)})
	}

	return &result.Routine, nil
}

// GetExerciseTemplates fetches exercise templates with pagination
func (c *Client) GetExerciseTemplates(page, pageSize int) (*ExerciseTemplatesResponse, error) {
	var result ExerciseTemplatesResponse
	resp, err := c.httpClient.R().
		SetQueryParams(map[string]string{
			"page":     fmt.Sprintf("%d", page),
			"pageSize": fmt.Sprintf("%d", pageSize),
		}).
		SetResult(&result).
		Get("/exercise_templates")

	if err != nil {
		return nil, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not marked as JSON is not decoded at all, so UnmarshalJSON
	// never ran. An empty account has an empty list, not a missing one.
	if result.ExerciseTemplates == nil {
		return nil, requestError(&decodeError{errors.New("response is not a JSON exercise templates page")})
	}

	return &result, nil
}

// GetRoutineFolders fetches routine folders
func (c *Client) GetRoutineFolders(page, pageSize int) (*RoutineFoldersResponse, error) {
	var result RoutineFoldersResponse
	resp, err := c.httpClient.R().
		SetQueryParams(map[string]string{
			"page":     fmt.Sprintf("%d", page),
			"pageSize": fmt.Sprintf("%d", pageSize),
		}).
		SetResult(&result).
		Get("/routine_folders")

	if err != nil {
		return nil, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not marked as JSON is not decoded at all, so UnmarshalJSON
	// never ran. An empty account has an empty list, not a missing one.
	if result.RoutineFolders == nil {
		return nil, requestError(&decodeError{errors.New("response is not a JSON routine folders page")})
	}

	return &result, nil
}

// handleResponse checks for API errors based on HTTP status code
func (c *Client) handleResponse(resp *resty.Response) error {
	switch resp.StatusCode() {
	case http.StatusOK, http.StatusCreated, http.StatusNoContent:
		return nil
	case http.StatusUnauthorized:
		return ErrInvalidAPIKey
	case http.StatusForbidden:
		return forbiddenError(resp.Body())
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusTooManyRequests:
		return ErrRateLimited
	default:
		if resp.StatusCode() >= 400 {
			return &APIError{
				ErrorCode:    "API_ERROR",
				ErrorMessage: fmt.Sprintf("API returned status %d: %s", resp.StatusCode(), resp.String()),
			}
		}
		return nil
	}
}

// forbiddenError explains a 403. The API sends a message when a free account
// reached a limit, such as its number of routines; ErrForbidden is for a 403
// without one.
func forbiddenError(body []byte) *APIError {
	var reply struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &reply) != nil || strings.TrimSpace(reply.Message) == "" {
		return ErrForbidden
	}
	return NewAPIErrorWithDetails(ErrForbidden.ErrorCode, reply.Message, reply.Error)
}

// CreateWorkout creates a new workout
func (c *Client) CreateWorkout(req *CreateWorkoutRequest) (*Workout, error) {
	var result WorkoutResponse
	resp, err := c.httpClient.R().
		SetBody(req).
		SetResult(&result).
		Post("/workouts")

	if err != nil {
		return nil, writeError(err, "hevycli workout list --all")
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.Workout.ID == "" {
		return nil, writeError(&decodeError{errors.New(`response has no workout "id"`)}, "hevycli workout list --all")
	}

	return &result.Workout, nil
}

// UpdateWorkout updates an existing workout
func (c *Client) UpdateWorkout(id string, req *UpdateWorkoutRequest) (*Workout, error) {
	var result WorkoutResponse
	resp, err := c.httpClient.R().
		SetBody(req).
		SetResult(&result).
		Put("/workouts/" + url.PathEscape(id))

	if err != nil {
		return nil, writeError(err, "hevycli workout get "+id)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.Workout.ID == "" {
		return nil, writeError(&decodeError{errors.New(`response has no workout "id"`)}, "hevycli workout get "+id)
	}

	return &result.Workout, nil
}

// CreateRoutine creates a new routine
func (c *Client) CreateRoutine(req *CreateRoutineRequest) (*Routine, error) {
	var result RoutineResponse
	resp, err := c.httpClient.R().
		SetBody(req).
		SetResult(&result).
		Post("/routines")

	if err != nil {
		return nil, writeError(err, "hevycli routine list --all")
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.Routine.ID == "" {
		return nil, writeError(&decodeError{errors.New(`response has no routine "id"`)}, "hevycli routine list --all")
	}

	return &result.Routine, nil
}

// UpdateRoutine updates an existing routine
func (c *Client) UpdateRoutine(id string, req *UpdateRoutineRequest) (*Routine, error) {
	var result RoutineResponse
	resp, err := c.httpClient.R().
		SetBody(req).
		SetResult(&result).
		Put("/routines/" + url.PathEscape(id))

	if err != nil {
		return nil, writeError(err, "hevycli routine get "+id)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.Routine.ID == "" {
		return nil, writeError(&decodeError{errors.New(`response has no routine "id"`)}, "hevycli routine get "+id)
	}

	return &result.Routine, nil
}

// CreateRoutineFolder creates a new routine folder
func (c *Client) CreateRoutineFolder(req *CreateRoutineFolderRequest) (*RoutineFolder, error) {
	var result RoutineFolderResponse
	resp, err := c.httpClient.R().
		SetBody(req).
		SetResult(&result).
		Post("/routine_folders")

	if err != nil {
		return nil, writeError(err, "hevycli folder list --all")
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.RoutineFolder.ID == 0 {
		return nil, writeError(&decodeError{errors.New(`response has no folder "id"`)}, "hevycli folder list --all")
	}

	return &result.RoutineFolder, nil
}

// GetRoutineFolder fetches a single routine folder by ID
func (c *Client) GetRoutineFolder(id int) (*RoutineFolder, error) {
	var result RoutineFolder
	resp, err := c.httpClient.R().
		SetResult(&result).
		Get("/routine_folders/" + strconv.Itoa(id))

	if err != nil {
		return nil, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// The API returns the bare folder. Without an ID, the body was something else.
	if result.ID == 0 {
		return nil, requestError(&decodeError{errors.New(`response has no folder "id"`)})
	}

	return &result, nil
}

// CreateCustomExercise creates a new custom exercise template. The API spec
// answers with only its ID, so every field the reply leaves out is taken from
// the request the API accepted.
func (c *Client) CreateCustomExercise(req *CreateCustomExerciseRequest) (*ExerciseTemplate, error) {
	var result ExerciseTemplateResponse
	resp, err := c.httpClient.R().
		SetBody(req).
		SetResult(&result).
		Post("/exercise_templates")

	if err != nil {
		return nil, writeError(err, "hevycli exercise list --all")
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.ExerciseTemplate.ID == "" {
		return nil, writeError(&decodeError{errors.New(`response has no exercise template "id"`)}, "hevycli exercise list --all")
	}

	template := &result.ExerciseTemplate
	template.fillFrom(req.Exercise)
	return template, nil
}

// GetExerciseTemplate fetches a single exercise template by ID
func (c *Client) GetExerciseTemplate(id string) (*ExerciseTemplate, error) {
	var result ExerciseTemplate
	resp, err := c.httpClient.R().
		SetResult(&result).
		Get("/exercise_templates/" + url.PathEscape(id))

	if err != nil {
		return nil, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// The API returns the bare template. Without an ID, the body was something else.
	if result.ID == "" {
		return nil, requestError(&decodeError{errors.New(`response has no exercise template "id"`)})
	}

	return &result, nil
}

// GetWorkoutEvents fetches workout events (updates/deletes) since a given time.
// A zero since fetches all events.
func (c *Client) GetWorkoutEvents(since time.Time, page, pageSize int) (*WorkoutEventsResponse, error) {
	var result WorkoutEventsResponse
	// A zero since means "no lower bound". The spec says an omitted since
	// defaults to 1970-01-01, but the live API then returns no events, so send
	// that default explicitly.
	if since.IsZero() {
		since = time.Unix(0, 0).UTC()
	}
	params := map[string]string{
		"page":     fmt.Sprintf("%d", page),
		"pageSize": fmt.Sprintf("%d", pageSize),
		"since":    since.Format(time.RFC3339),
	}
	resp, err := c.httpClient.R().
		SetQueryParams(params).
		SetResult(&result).
		Get("/workouts/events")

	if err != nil {
		return nil, requestError(err)
	}

	if err := c.handleResponse(resp); err != nil {
		return nil, err
	}

	// A non-JSON body (for example an HTML error page with status 200) is not
	// decoded at all, so the "events" check in UnmarshalJSON never runs.
	if result.WorkoutEvents == nil {
		return nil, requestError(&decodeError{errors.New("response is not a JSON workout events page")})
	}

	return &result, nil
}

// decodeError marks an error returned while unmarshaling a response body.
type decodeError struct{ err error }

func (e *decodeError) Error() string { return e.err.Error() }
func (e *decodeError) Unwrap() error { return e.err }

// unmarshalJSON is the client's JSON unmarshaler. It wraps every failure in a
// decodeError so that requestError can tell decode failures, including those
// from custom UnmarshalJSON methods such as time.Time, apart from other errors.
func unmarshalJSON(data []byte, v any) error {
	if err := json.Unmarshal(data, v); err != nil {
		return &decodeError{err: err}
	}
	return nil
}

// requestError converts a failed request into an APIError. A response body
// that fails to unmarshal is reported as DECODE_ERROR; everything else is
// NETWORK_ERROR. It relies on the decodeError marker from unmarshalJSON rather
// than resty's RawResponse, because RawResponse is set before the body is read
// or un-gzipped and so cannot distinguish a decode failure from a body-read or
// gzip failure.
//
// Like every other APIError, it gives only the reason. The caller says what
// failed.
func requestError(err error) *APIError {
	var decErr *decodeError
	if errors.As(err, &decErr) {
		return &APIError{
			ErrorCode:    "DECODE_ERROR",
			ErrorMessage: fmt.Sprintf("decoding response: %v", err),
		}
	}
	return &APIError{
		ErrorCode:    "NETWORK_ERROR",
		ErrorMessage: err.Error(),
	}
}

// writeError is requestError for a create or update. A reply that cannot be
// decoded still means Hevy accepted the request, so the change was probably
// saved, and sending it again could save it twice. checkCommand is the command
// that shows whether it was saved.
func writeError(err error, checkCommand string) *APIError {
	apiErr := requestError(err)
	if apiErr.ErrorCode == "DECODE_ERROR" {
		apiErr.ErrorDetails = fmt.Sprintf("Hevy accepted the request, so the change was probably saved. Check with '%s' before you try again", checkCommand)
	}
	return apiErr
}
