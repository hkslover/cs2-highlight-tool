package app

import (
	"context"
	"reflect"
	"testing"
)

func TestImportCoordinatorSharesCompleteIndependentPathSlices(t *testing.T) {
	c := newPlatformImportCoordinator()
	key := platformImportKey{platform: platformImportMatches, matchID: "2400778"}
	started, release := make(chan struct{}), make(chan struct{})
	type result struct {
		paths []string
		err   error
	}
	results := make(chan result, 2)
	owned := []string{"a.dem", "b.dem"}
	go func() {
		paths, _, err := c.doPaths(context.Background(), context.Background(), key, func(context.Context) ([]string, error) { close(started); <-release; return owned, nil })
		results <- result{paths, err}
	}()
	<-started
	go func() {
		paths, _, err := c.doPaths(context.Background(), context.Background(), key, func(context.Context) ([]string, error) { t.Error("duplicate batch executed"); return nil, nil })
		results <- result{paths, err}
	}()
	waitForImportWaiters(t, c, key, 1)
	close(release)
	first, second := <-results, <-results
	if first.err != nil || second.err != nil || !reflect.DeepEqual(first.paths, owned) || !reflect.DeepEqual(second.paths, owned) {
		t.Fatalf("first=%+v second=%+v", first, second)
	}
	first.paths[0] = "changed"
	if second.paths[0] != "a.dem" || owned[0] != "a.dem" {
		t.Fatal("batch slices alias across callers")
	}
}
