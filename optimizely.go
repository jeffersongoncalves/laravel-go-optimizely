// Package optimizely is an Optimizely REST API v2 client for Laravel for Go: projects,
// experiments and results, campaigns, audiences, events and pages.
package optimizely

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from OPTIMIZELY_* env vars.
type Config struct {
	// APIKey (OPTIMIZELY_API_KEY) is a personal access token.
	APIKey string
	// BaseURL (OPTIMIZELY_BASE_URL), default https://api.optimizely.com/v2.
	BaseURL string
	// ProjectID (OPTIMIZELY_PROJECT_ID) is the default project; 0 means none.
	ProjectID int
	// DefaultPerPage (OPTIMIZELY_DEFAULT_PER_PAGE), default 25.
	DefaultPerPage int
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config {
	return Config{BaseURL: "https://api.optimizely.com/v2", DefaultPerPage: 25}
}

var (
	// ErrMissingProjectID is returned, before sending anything, when no project id is configured.
	ErrMissingProjectID = errors.New("A project id is required. Use Project(id) or set OPTIMIZELY_PROJECT_ID.")
	// ErrEmptyName is returned, before sending anything, for a blank name.
	ErrEmptyName = errors.New(`The "name" argument must not be empty.`)
)

// APIError is a call Optimizely refused: its message, error or first error message, the HTTP
// status and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    any
}

func (e *APIError) Error() string { return e.Message }

// Page is paging: Page (default 1) and PerPage (default from config).
type Page struct {
	Page, PerPage int
}

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads OPTIMIZELY_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("OPTIMIZELY_API_KEY", "")
	cfg.BaseURL = env.String("OPTIMIZELY_BASE_URL", cfg.BaseURL)
	cfg.ProjectID = env.Int("OPTIMIZELY_PROJECT_ID", 0)
	cfg.DefaultPerPage = env.Int("OPTIMIZELY_DEFAULT_PER_PAGE", cfg.DefaultPerPage)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

// Project returns a client for another project.
func (c *Client) Project(id int) *Client {
	cfg := c.config
	cfg.ProjectID = id
	return WithConfig(cfg)
}

func (c *Client) send(ctx context.Context, method, path string, query url.Values, body any) (any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).Token(c.config.APIKey).AcceptJSON()
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[any]()
	if res.Failed() {
		message := fmt.Sprintf("Optimizely API error (HTTP %d).", res.Status)
		obj, _ := data.(map[string]any)
		first := map[string]any{}
		if errs, ok := obj["errors"].([]any); ok && len(errs) > 0 {
			first, _ = errs[0].(map[string]any)
		}
		for _, m := range []any{obj["message"], obj["error"], first["message"]} {
			if s, ok := m.(string); ok {
				message = s
				break
			}
		}
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

func object(data any, err error) (map[string]any, error) {
	if err != nil {
		return nil, err
	}
	obj, _ := data.(map[string]any)
	return obj, nil
}

func rows(data any, err error) ([]map[string]any, error) {
	if err != nil {
		return nil, err
	}
	items, _ := data.([]any)
	list := []map[string]any{}
	for _, item := range items {
		if row, ok := item.(map[string]any); ok {
			list = append(list, row)
		}
	}
	return list, nil
}

// Get sends a GET to any path (decoded JSON: an object, an array, ...).
func (c *Client) Get(ctx context.Context, path string, query url.Values) (any, error) {
	return c.send(ctx, http.MethodGet, path, query, nil)
}

// Post sends a POST with a JSON body.
func (c *Client) Post(ctx context.Context, path string, body any) (any, error) {
	return c.send(ctx, http.MethodPost, path, nil, body)
}

// Patch sends a PATCH with a JSON body.
func (c *Client) Patch(ctx context.Context, path string, body any) (any, error) {
	return c.send(ctx, http.MethodPatch, path, nil, body)
}

// Delete sends a DELETE.
func (c *Client) Delete(ctx context.Context, path string) (any, error) {
	return c.send(ctx, http.MethodDelete, path, nil, nil)
}

func (c *Client) paging(p Page) url.Values {
	page, perPage := p.Page, p.PerPage
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = c.config.DefaultPerPage
	}
	return url.Values{"page": {strconv.Itoa(page)}, "per_page": {strconv.Itoa(perPage)}}
}

// scoped is a project-scoped listing.
func (c *Client) scoped(ctx context.Context, path string, p Page, extra url.Values) ([]map[string]any, error) {
	if c.config.ProjectID == 0 {
		return nil, ErrMissingProjectID
	}
	query := c.paging(p)
	query.Set("project_id", strconv.Itoa(c.config.ProjectID))
	for k, v := range extra {
		query[k] = v
	}
	return rows(c.Get(ctx, path, query))
}

func named(name string) error {
	if strings.TrimSpace(name) == "" {
		return ErrEmptyName
	}
	return nil
}

func (c *Client) Projects(ctx context.Context, p Page) ([]map[string]any, error) {
	return rows(c.Get(ctx, "/projects", c.paging(p)))
}

func (c *Client) GetProject(ctx context.Context, id int) (map[string]any, error) {
	return object(c.Get(ctx, fmt.Sprintf("/projects/%d", id), nil))
}

// CreateProject creates a project; platform (web, custom, ...) is omitted when empty.
func (c *Client) CreateProject(ctx context.Context, name, platform string) (map[string]any, error) {
	if err := named(name); err != nil {
		return nil, err
	}
	body := map[string]any{"name": name}
	if platform != "" {
		body["platform"] = platform
	}
	return object(c.Post(ctx, "/projects", body))
}

func (c *Client) UpdateProject(ctx context.Context, id int, attributes map[string]any) (map[string]any, error) {
	return object(c.Patch(ctx, fmt.Sprintf("/projects/%d", id), attributes))
}

// Experiments lists the project's experiments, of one status when status is not empty.
func (c *Client) Experiments(ctx context.Context, status string, p Page) ([]map[string]any, error) {
	extra := url.Values{}
	if status != "" {
		extra.Set("status", status)
	}
	return c.scoped(ctx, "/experiments", p, extra)
}

func (c *Client) Experiment(ctx context.Context, id int) (map[string]any, error) {
	return object(c.Get(ctx, fmt.Sprintf("/experiments/%d", id), nil))
}

// CreateExperiment creates a not_started experiment in the project; kind is a/b, multivariate,
// ...; trafficAllocation is omitted when 0.
func (c *Client) CreateExperiment(ctx context.Context, name, kind string, trafficAllocation int) (map[string]any, error) {
	if err := named(name); err != nil {
		return nil, err
	}
	if c.config.ProjectID == 0 {
		return nil, ErrMissingProjectID
	}
	body := map[string]any{"project_id": c.config.ProjectID, "name": name, "type": kind, "status": "not_started"}
	if trafficAllocation != 0 {
		body["traffic_allocation"] = trafficAllocation
	}
	return object(c.Post(ctx, "/experiments", body))
}

func (c *Client) UpdateExperiment(ctx context.Context, id int, attributes map[string]any) (map[string]any, error) {
	return object(c.Patch(ctx, fmt.Sprintf("/experiments/%d", id), attributes))
}

func (c *Client) ArchiveExperiment(ctx context.Context, id int) (map[string]any, error) {
	return c.UpdateExperiment(ctx, id, map[string]any{"status": "archived"})
}

// ExperimentResults returns results, between two ISO 8601 times when they are not empty.
func (c *Client) ExperimentResults(ctx context.Context, id int, startTime, endTime string) (map[string]any, error) {
	query := url.Values{}
	if startTime != "" {
		query.Set("start_time", startTime)
	}
	if endTime != "" {
		query.Set("end_time", endTime)
	}
	return object(c.Get(ctx, fmt.Sprintf("/experiments/%d/results", id), query))
}

func (c *Client) Campaigns(ctx context.Context, p Page) ([]map[string]any, error) {
	return c.scoped(ctx, "/campaigns", p, nil)
}

func (c *Client) Campaign(ctx context.Context, id int) (map[string]any, error) {
	return object(c.Get(ctx, fmt.Sprintf("/campaigns/%d", id), nil))
}

func (c *Client) CampaignResults(ctx context.Context, id int) (map[string]any, error) {
	return object(c.Get(ctx, fmt.Sprintf("/campaigns/%d/results", id), nil))
}

func (c *Client) Audiences(ctx context.Context, p Page) ([]map[string]any, error) {
	return c.scoped(ctx, "/audiences", p, nil)
}

func (c *Client) Audience(ctx context.Context, id int) (map[string]any, error) {
	return object(c.Get(ctx, fmt.Sprintf("/audiences/%d", id), nil))
}

func (c *Client) Events(ctx context.Context, p Page) ([]map[string]any, error) {
	return c.scoped(ctx, "/events", p, nil)
}

func (c *Client) Pages(ctx context.Context, p Page) ([]map[string]any, error) {
	return c.scoped(ctx, "/pages", p, nil)
}
