package service

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type upstreamReleaseClientStub struct {
	GitHubReleaseClient
	repos   []string
	release *GitHubRelease
	err     error
}

func (client *upstreamReleaseClientStub) FetchLatestRelease(_ context.Context, repo string) (*GitHubRelease, error) {
	client.repos = append(client.repos, repo)
	return client.release, client.err
}

func TestUpstreamReleaseUsesSyncBaselineAndPreservesCachedUpdateOnFailure(t *testing.T) {
	client := &upstreamReleaseClientStub{release: &GitHubRelease{TagName: "v0.99.0", HTMLURL: "https://example.invalid"}}
	updates := NewUpdateService(nil, client, "1.99.0", "release")
	ctx := t.Context()

	info := updates.CheckUpstreamRelease(ctx, false)
	require.Equal(t, "v"+strings.TrimSpace(upstreamSub2APIVersion), info.SyncedVersion)
	require.True(t, info.HasUpdate)
	require.Equal(t, "https://github.com/Wei-Shaw/sub2api/releases/tag/v0.99.0", info.ReleaseURL)
	require.Equal(t, info, updates.CheckUpstreamRelease(ctx, false))
	require.Equal(t, []string{"Wei-Shaw/sub2api"}, client.repos)

	client.err = errors.New("unreachable")
	stale := updates.CheckUpstreamRelease(ctx, true)
	require.True(t, stale.Unavailable)
	stale.Unavailable = false
	require.Equal(t, info, stale)
	require.Len(t, client.repos, 2)

	client.err = nil
	client.release = &GitHubRelease{TagName: info.SyncedVersion}
	current := updates.CheckUpstreamRelease(ctx, true)
	require.False(t, current.HasUpdate)
	require.False(t, current.Unavailable)
}

func TestUpstreamReleaseDoesNotAdvertisePrereleases(t *testing.T) {
	client := &upstreamReleaseClientStub{release: &GitHubRelease{TagName: "v0.99.0-rc.1"}}
	info := NewUpdateService(nil, client, "1.99.0", "release").CheckUpstreamRelease(t.Context(), false)
	require.False(t, info.HasUpdate)
	require.True(t, info.Unavailable)
	require.Empty(t, info.LatestVersion)
}

func TestEmbeddedUpstreamVersionMatchesSyncRecord(t *testing.T) {
	data, err := os.ReadFile("../../../.github/upstream-sync.json")
	require.NoError(t, err)
	var record struct {
		Repository string `json:"repository"`
		Version    string `json:"version"`
	}
	require.NoError(t, json.Unmarshal(data, &record))
	require.Equal(t, upstreamSub2APIRepo, record.Repository)
	require.Equal(t, record.Version, strings.TrimSpace(upstreamSub2APIVersion))
	require.True(t, stableUpstreamTag("v"+record.Version))
}
