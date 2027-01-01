package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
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
	c.httpClient.GetClient().CheckRedirect = checkRedirect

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

// checkRedirect stops at a redirect that would turn a create or update into a
// read: http.Client follows a 301, 302 or 303 with a GET and no body, so the
// change would be lost. It also stops where the API key must not go: at a host
// name other than the configured one (another port is fine), and at http after https.
// http.Client would send the api-key header there; it only drops headers it
// knows, such as Authorization. handleResponse then reports the redirect itself.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if req.Method != via[0].Method {
		return http.ErrUseLastResponse
	}
	if !strings.EqualFold(req.URL.Hostname(), via[0].URL.Hostname()) {
		return http.ErrUseLastResponse
	}
	if via[len(via)-1].URL.Scheme == "https" && req.URL.Scheme != "https" {
		return http.ErrUseLastResponse
	}
	if len(via) >= 10 { // the limit http.Client has without a CheckRedirect
		return errors.New("stopped after 10 redirects")
	}
	return nil
}

// redirectedError explains a redirect that was not followed.
func (c *Client) redirectedError(resp *resty.Response) *APIError {
	target := "another address without saying where"
	if location, err := resp.RawResponse.Location(); err == nil {
		target = location.Redacted()
	}
	from := c.baseURL
	if base, err := url.Parse(from); err == nil {
		from = base.Redacted()
	}
	unsent := "The change"
	if resp.Request.Method == http.MethodGet {
		unsent = "The API key"
	}
	return NewAPIErrorWithDetails(
		"REDIRECTED",
		fmt.Sprintf("%s redirects to %s", from, target),
		unsent+" was not sent on to that address. Correct the API address (api.base_url or HEVYCLI_API_BASE_URL) and try again",
	).WithStatus(resp.StatusCode())
}

// handleResponse checks for API errors based on HTTP status code
func (c *Client) handleResponse(resp *resty.Response) error {
	if resp.StatusCode() >= 300 && resp.StatusCode() < 400 {
		return c.redirectedError(resp)
	}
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
				HTTPStatus:   resp.StatusCode(),
				Refused:      resp.StatusCode() < 500,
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
	return NewAPIErrorWithDetails(ErrForbidden.ErrorCode, reply.Message, reply.Error).WithStatus(http.StatusForbidden)
}

// CreateWorkout creates a new workout
func (c *Client) CreateWorkout(req *CreateWorkoutRequest) (*Workout, error) {
	var result WorkoutResponse
	write := c.newWrite("hevycli workout list --all")
	resp, err := write.
		SetBody(req).
		SetResult(&result).
		Post("/workouts")

	if err != nil {
		return nil, write.failed(err)
	}

	if err := write.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.Workout.ID == "" {
		return nil, write.failed(&decodeError{errors.New(`response has no workout "id"`)})
	}

	return &result.Workout, nil
}

// UpdateWorkout updates an existing workout
func (c *Client) UpdateWorkout(id string, req *UpdateWorkoutRequest) (*Workout, error) {
	var result WorkoutResponse
	write := c.newWrite("hevycli workout get " + id)
	resp, err := write.
		SetBody(req).
		SetResult(&result).
		Put("/workouts/" + url.PathEscape(id))

	if err != nil {
		return nil, write.failed(err)
	}

	if err := write.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.Workout.ID == "" {
		return nil, write.failed(&decodeError{errors.New(`response has no workout "id"`)})
	}

	return &result.Workout, nil
}

// CreateRoutine creates a new routine
func (c *Client) CreateRoutine(req *CreateRoutineRequest) (*Routine, error) {
	var result RoutineResponse
	write := c.newWrite("hevycli routine list --all")
	resp, err := write.
		SetBody(req).
		SetResult(&result).
		Post("/routines")

	if err != nil {
		return nil, write.failed(err)
	}

	if err := write.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.Routine.ID == "" {
		return nil, write.failed(&decodeError{errors.New(`response has no routine "id"`)})
	}

	return &result.Routine, nil
}

// UpdateRoutine updates an existing routine
func (c *Client) UpdateRoutine(id string, req *UpdateRoutineRequest) (*Routine, error) {
	var result RoutineResponse
	write := c.newWrite("hevycli routine get " + id)
	resp, err := write.
		SetBody(req).
		SetResult(&result).
		Put("/routines/" + url.PathEscape(id))

	if err != nil {
		return nil, write.failed(err)
	}

	if err := write.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.Routine.ID == "" {
		return nil, write.failed(&decodeError{errors.New(`response has no routine "id"`)})
	}

	return &result.Routine, nil
}

// CreateRoutineFolder creates a new routine folder
func (c *Client) CreateRoutineFolder(req *CreateRoutineFolderRequest) (*RoutineFolder, error) {
	var result RoutineFolderResponse
	write := c.newWrite("hevycli folder list --all")
	resp, err := write.
		SetBody(req).
		SetResult(&result).
		Post("/routine_folders")

	if err != nil {
		return nil, write.failed(err)
	}

	if err := write.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.RoutineFolder.ID == 0 {
		return nil, write.failed(&decodeError{errors.New(`response has no folder "id"`)})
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
	write := c.newWrite("hevycli exercise list --custom")
	resp, err := write.
		SetBody(req).
		SetResult(&result).
		Post("/exercise_templates")

	if err != nil {
		return nil, write.failed(err)
	}

	if err := write.handleResponse(resp); err != nil {
		return nil, err
	}

	// A body that is not JSON is not decoded at all, so UnmarshalJSON never ran.
	if result.ExerciseTemplate.ID == "" {
		return nil, write.failed(&decodeError{errors.New(`response has no exercise template "id"`)})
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
		"since":    since.UTC().Format(time.RFC3339),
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

// write is a request that creates or updates something. If it fails, the change
// may have been saved all the same, and sending it again could save it twice.
type write struct {
	*resty.Request
	client       *Client
	checkCommand string      // shows whether the change was saved
	connected    atomic.Bool // set just before the request is sent
}

// newWrite returns a write whose outcome checkCommand shows.
func (c *Client) newWrite(checkCommand string) *write {
	w := &write{client: c, checkCommand: checkCommand}
	// The error does not tell whether the request was sent: http.Client replaces
	// the cause of a timeout with its own. A connection is handed over only once
	// it is ready for use, so without one nothing was sent.
	w.Request = c.httpClient.R().SetContext(httptrace.WithClientTrace(context.Background(), &httptrace.ClientTrace{
		GotConn: func(httptrace.GotConnInfo) { w.connected.Store(true) },
	}))
	return w
}

// failed is requestError for a write. Its details say whether the change may
// have been saved. A reply that cannot be decoded still means Hevy accepted the
// request; without a whole reply, that is unknown.
func (w *write) failed(err error) *APIError {
	apiErr := requestError(err)
	switch {
	case apiErr.ErrorCode == "DECODE_ERROR":
		apiErr.ErrorDetails = w.details("Hevy accepted the request, so the change was probably saved")
		apiErr.MayBeSaved = true
	case w.connected.Load():
		apiErr.ErrorDetails = w.details(mayBeSavedOutcome)
		apiErr.MayBeSaved = true
	}
	return apiErr
}

// handleResponse is Client.handleResponse for a write. A 5xx does not tell
// whether the change was saved: a gateway in front of Hevy can give up on a
// request that Hevy completes, and Hevy can fail after the save. A 4xx is a
// refusal, so nothing was saved.
func (w *write) handleResponse(resp *resty.Response) error {
	err := w.client.handleResponse(resp)
	var apiErr *APIError
	if resp.StatusCode() < 500 || !errors.As(err, &apiErr) {
		return err
	}
	saved := *apiErr
	saved.ErrorDetails = w.details(mayBeSavedOutcome)
	saved.MayBeSaved = true
	return &saved
}

// mayBeSavedOutcome is what is known about a write without a clear answer.
const mayBeSavedOutcome = "Hevy may have received the request, so the change may have been saved"

// details adds to outcome how to find out whether the change was saved.
func (w *write) details(outcome string) string {
	return fmt.Sprintf("%s. Check with '%s' before you try again", outcome, w.checkCommand)
}
