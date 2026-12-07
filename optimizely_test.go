package optimizely_test

import (
	"errors"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/jeffersongoncalves/laravel-go-optimizely"
)

func client(project int) *optimizely.Client {
	cfg := optimizely.DefaultConfig()
	cfg.APIKey, cfg.ProjectID = "tok", project
	return optimizely.WithConfig(cfg)
}

func TestCallsTheAPI(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{Packages: []laravel.Package{optimizely.New()}})
	http := httpclienttest.New(app).
		Respond("*/experiments?*", httpclienttest.JSON([]any{map[string]any{"id": 9}})).
		Respond("*", httpclienttest.JSON(map[string]any{"id": 9}))
	ctx := app.Context()
	o := client(100)

	list, err := o.Experiments(ctx, "running", optimizely.Page{})
	if err != nil || len(list) != 1 || list[0]["id"] != float64(9) {
		t.Fatalf("experiments = %v, %v", list, err)
	}
	if _, err := o.Project(200).CreateExperiment(ctx, "Hero copy", "a/b", 5000); err != nil {
		t.Fatal(err)
	}
	if _, err := o.ArchiveExperiment(ctx, 9); err != nil {
		t.Fatal(err)
	}

	sent := http.Sent()
	if sent[0].URL != "https://api.optimizely.com/v2/experiments?page=1&per_page=25&project_id=100&status=running" ||
		!sent[0].HasHeader("Authorization", "Bearer tok") {
		t.Errorf("sent[0] = %s %v", sent[0].URL, sent[0].Header)
	}
	body, _ := sent[1].JSON[map[string]any]()
	if !reflect.DeepEqual(body, map[string]any{"project_id": float64(200), "name": "Hero copy", "type": "a/b", "status": "not_started", "traffic_allocation": float64(5000)}) {
		t.Errorf("body = %v", body)
	}
	archived, _ := sent[2].JSON[map[string]any]()
	if sent[2].Method != "PATCH" || !reflect.DeepEqual(archived, map[string]any{"status": "archived"}) {
		t.Errorf("sent[2] = %s %v", sent[2].Method, archived)
	}
}

func TestErrors(t *testing.T) {
	app := laraveltest.New(t, laravel.Options{})
	httpclienttest.New(app).Respond("*", httpclienttest.JSON(map[string]any{"message": "You do not have permission"}).WithStatus(403))
	ctx := app.Context()

	if _, err := client(0).Events(ctx, optimizely.Page{}); !errors.Is(err, optimizely.ErrMissingProjectID) {
		t.Errorf("err = %v", err)
	}
	if _, err := client(1).CreateProject(ctx, " ", ""); !errors.Is(err, optimizely.ErrEmptyName) {
		t.Errorf("err = %v", err)
	}
	_, err := client(0).Projects(ctx, optimizely.Page{})
	var api *optimizely.APIError
	if !errors.As(err, &api) || api.Status != 403 || api.Message != "You do not have permission" {
		t.Errorf("err = %v", err)
	}
}
