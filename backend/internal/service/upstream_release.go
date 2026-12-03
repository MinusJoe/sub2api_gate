package service

import (
	"context"
	_ "embed"
	"strings"
	"sync"
	"time"

	"golang.org/x/mod/semver"
	"golang.org/x/sync/singleflight"
)

//go:embed upstream_sub2api_version.txt
var upstreamSub2APIVersion string

const upstreamSub2APIRepo = "Wei-Shaw/sub2api"

type UpstreamReleaseInfo struct {
	SyncedVersion string `json:"synced_version"`
	LatestVersion string `json:"latest_version,omitempty"`
	HasUpdate     bool   `json:"has_update"`
	Unavailable   bool   `json:"unavailable"`
	ReleaseURL    string `json:"release_url"`
}

type upstreamReleaseCheck struct {
	mu        sync.RWMutex
	info      UpstreamReleaseInfo
	expiresAt time.Time
	flight    singleflight.Group
}

func (s *UpdateService) CheckUpstreamRelease(ctx context.Context, force bool) UpstreamReleaseInfo {
	if info, fresh := s.cachedUpstreamRelease(); !force && fresh {
		return info
	}
	result := s.upstream.flight.DoChan("release", func() (any, error) {
		info, fresh := s.cachedUpstreamRelease()
		if !force && fresh {
			return info, nil
		}
		fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 4*time.Second)
		defer cancel()
		release, err := s.githubClient.FetchLatestRelease(fetchCtx, upstreamSub2APIRepo)
		ttl := time.Minute
		if err != nil || release == nil || release.Draft || release.Prerelease || !stableUpstreamTag(release.TagName) {
			info.Unavailable = true
		} else {
			info.LatestVersion = release.TagName
			info.HasUpdate = semver.Compare(info.SyncedVersion, release.TagName) < 0
			info.Unavailable = false
			info.ReleaseURL = "https://github.com/" + upstreamSub2APIRepo + "/releases/tag/" + release.TagName
			ttl = time.Duration(updateCacheTTL) * time.Second
		}
		s.upstream.mu.Lock()
		s.upstream.info = info
		s.upstream.expiresAt = time.Now().Add(ttl)
		s.upstream.mu.Unlock()
		return info, nil
	})
	select {
	case completed := <-result:
		if info, ok := completed.Val.(UpstreamReleaseInfo); ok {
			return info
		}
	case <-ctx.Done():
	}
	info, _ := s.cachedUpstreamRelease()
	info.Unavailable = true
	return info
}

func (s *UpdateService) cachedUpstreamRelease() (UpstreamReleaseInfo, bool) {
	s.upstream.mu.RLock()
	defer s.upstream.mu.RUnlock()
	if s.upstream.expiresAt.IsZero() {
		return UpstreamReleaseInfo{
			SyncedVersion: "v" + strings.TrimSpace(upstreamSub2APIVersion),
			ReleaseURL:    "https://github.com/" + upstreamSub2APIRepo + "/releases/latest",
		}, false
	}
	return s.upstream.info, time.Now().Before(s.upstream.expiresAt)
}

func stableUpstreamTag(tag string) bool {
	return semver.IsValid(tag) && semver.Canonical(tag) == tag && semver.Prerelease(tag) == ""
}
