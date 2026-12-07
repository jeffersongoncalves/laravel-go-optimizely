![Laravel Go Optimizely](banners/laravel-go-optimizely.png)

# Laravel Go Optimizely

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-optimizely?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-optimizely/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-optimizely/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-optimizely/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-optimizely?style=flat-square)](LICENSE.md)

[Optimizely](https://docs.developers.optimizely.com/web-experimentation/reference) REST API v2 client for [Laravel for Go](https://go.laravel.com): projects, experiments and their results, campaigns, audiences, events and pages.

Go port of [jeffersongoncalves/laravel-optimizely](https://github.com/jeffersongoncalves/laravel-optimizely).

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-optimizely
```

```go
import optimizely "github.com/jeffersongoncalves/laravel-go-optimizely"

laravel.Options{
	Packages: []laravel.Package{optimizely.New()},
}
```

| Env | Default | |
|---|---|---|
| `OPTIMIZELY_API_KEY` | | Personal access token |
| `OPTIMIZELY_PROJECT_ID` | | Default project for the project-scoped listings |
| `OPTIMIZELY_BASE_URL` | `https://api.optimizely.com/v2` | |
| `OPTIMIZELY_DEFAULT_PER_PAGE` | `25` | |

## Usage

```go
o := optimizely.From(ctx)

o.Projects(ctx, optimizely.Page{})
o.CreateProject(ctx, "Website", "web")
o.UpdateProject(ctx, 100, map[string]any{"description": "Main site"})

o.Experiments(ctx, "running", optimizely.Page{Page: 2, PerPage: 50})
o.CreateExperiment(ctx, "Hero copy", "a/b", 5000) // not_started, in the configured project
o.ArchiveExperiment(ctx, 9)
o.ExperimentResults(ctx, 9, "2026-11-01T00:00:00Z", "")

o.Campaigns(ctx, optimizely.Page{})
o.CampaignResults(ctx, 7)
o.Audiences(ctx, optimizely.Page{})
o.Events(ctx, optimizely.Page{})
o.Project(200).Pages(ctx, optimizely.Page{}) // another project

o.Get(ctx, "/attributes", url.Values{"project_id": {"100"}}) // any other endpoint
```

Errors come back as `error`: `ErrMissingProjectID` or `ErrEmptyName` (nothing sent), `*APIError` with Optimizely's message, status and body, or the HTTP error. `optimizely.WithConfig(cfg)` builds a client without the env.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
