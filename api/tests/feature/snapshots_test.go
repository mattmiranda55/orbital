package feature_test

import (
	"testing"

	"app/models"
	"app/tests"
)

func TestSnapshotsAreServedAndRefreshedWhenASyncPutsNewData(t *testing.T) {
	client := tests.New(t)

	if err := models.PutSnapshot(client.Context(), "tle", map[string]any{"OBJECT_NAME": "ISS (ZARYA)", "EPOCH": "2026-12-01T10:00:00"}); err != nil {
		t.Fatal(err)
	}
	client.GetJSON("/api/tle").AssertOK().AssertExactJSON(map[string]any{"OBJECT_NAME": "ISS (ZARYA)", "EPOCH": "2026-12-01T10:00:00"})

	if err := models.PutSnapshot(client.Context(), "tle", map[string]any{"OBJECT_NAME": "ISS (ZARYA)", "EPOCH": "2026-12-02T10:00:00"}); err != nil {
		t.Fatal(err)
	}
	client.GetJSON("/api/tle").AssertOK().AssertJSONPath("EPOCH", "2026-12-02T10:00:00")
}

func TestEachSnapshotRouteServesItsOwnKey(t *testing.T) {
	client := tests.New(t)

	for key, body := range map[string]any{
		"station": map[string]any{"docked": []any{}},
		"news":    []any{map[string]any{"title": "Starship flies"}},
	} {
		if err := models.PutSnapshot(client.Context(), key, body); err != nil {
			t.Fatal(err)
		}
	}

	client.GetJSON("/api/station").AssertOK().AssertExactJSON(map[string]any{"docked": []any{}})
	client.GetJSON("/api/news").AssertOK().AssertJSONPath("0.title", "Starship flies")
}

func TestAMissingSnapshotIsNotFound(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/station").AssertNotFound()
}
