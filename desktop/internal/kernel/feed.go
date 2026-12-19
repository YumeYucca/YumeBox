// SPDX-License-Identifier: AGPL-3.0-only
package kernel

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Production builds pin both values at link time. The development index and
// imported profiles cannot enable the release channel or replace its key.
var FeedURL, FeedKey string
var online atomic.Pointer[releaseCatalog]
var feedMu sync.Mutex

const maxFeed = 1 << 20

type releaseCatalog struct {
	revision uint64
	builds   []Build
}
type signedIndex struct {
	Document  []byte
	Signature string
}

func FeedEnabled() bool           { return FeedURL != "" && FeedKey != "" }
func feedPath(root string) string { return filepath.Join(root, "kernel-feed.json") }
func parseFeed(envelope []byte, key string, previous *releaseCatalog, now time.Time) (*releaseCatalog, error) {
	var signed signedIndex
	if len(envelope) > maxFeed || json.Unmarshal(envelope, &signed) != nil {
		return nil, errors.New("内核更新包格式错误")
	}
	entries, err := verifyWithKey(signed.Document, signed.Signature, key)
	if err != nil {
		return nil, err
	}
	var meta struct {
		Revision uint64
		Expires  time.Time
	}
	if err := json.Unmarshal(signed.Document, &meta); err != nil {
		return nil, err
	}
	if meta.Revision == 0 || meta.Expires.IsZero() || (!now.IsZero() && !meta.Expires.After(now)) {
		return nil, errors.New("内核索引已过期或缺少版本信息")
	}
	base, err := verify(index, signature)
	if err != nil {
		return nil, err
	}
	if previous != nil {
		if meta.Revision <= previous.revision {
			return nil, errors.New("内核索引版本未增加")
		}
		base = previous.builds
	}
	// Require a cumulative feed. Old signed IDs remain addressable for rollback,
	// and an existing binary can never silently change identity under its ID.
	table := make(map[string]Build, len(entries))
	for _, item := range entries {
		table[item.ID] = item
	}
	for _, prior := range base {
		if entry, ok := table[prior.ID]; !ok || entry != prior {
			return nil, errors.New("内核索引改变了已知版本或缺少回退版本")
		}
	}
	return &releaseCatalog{meta.Revision, entries}, nil
}

func LoadFeed(root string) error {
	if !FeedEnabled() {
		return nil
	}
	feedMu.Lock()
	defer feedMu.Unlock()
	f, err := os.Open(feedPath(root))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, maxFeed+1))
	if err != nil {
		return err
	}
	// Expiry applies to incoming updates. A previously verified local version
	// must remain bootable offline even if the release host is down.
	catalog, err := parseFeed(raw, FeedKey, nil, time.Time{})
	if err != nil {
		return err
	}
	online.Store(catalog)
	return nil
}
func RefreshFeed(ctx context.Context, root string) error {
	if !FeedEnabled() {
		return errors.New("尚未配置更新源")
	}
	client := &http.Client{Timeout: 25 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return updateFeed(ctx, root, client, FeedURL, FeedKey)
}
func updateFeed(ctx context.Context, root string, client *http.Client, source, key string) error {
	u, err := url.Parse(source)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.TrimSpace(key) == "" {
		return errors.New("无效的内核更新源")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("读取内核更新 HTTP %d", res.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxFeed+1))
	if err != nil {
		return err
	}
	feedMu.Lock()
	defer feedMu.Unlock()
	next, err := parseFeed(raw, key, online.Load(), time.Now())
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(root, ".kernel-feed-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err = io.Copy(file, bytes.NewReader(raw)); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), feedPath(root)); err != nil {
		return err
	}
	online.Store(next)
	return nil
}
