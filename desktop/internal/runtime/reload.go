// SPDX-License-Identifier: AGPL-3.0-only
package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Reload only inside a single core home. Credentials and listeners belong to
// the live process, so an in-place reload must keep them stable.
func (r *Coordinator) reload(ctx context.Context, p, next *process) error {
	var config map[string]any
	if err := json.Unmarshal(next.config, &config); err != nil {
		return err
	}
	config["secret"] = p.Secret
	config["external-controller"] = p.Endpoint[len("http://"):]
	raw, err := json.Marshal(config)
	if err != nil {
		return err
	}
	if err = p.apply(ctx, raw); err != nil {
		restore, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if undo := p.apply(restore, p.config); undo != nil {
			return errors.Join(err, fmt.Errorf("回滚失败 · %w", undo), r.stop())
		}
		return err
	}
	r.generation++
	p.Generation = r.generation
	p.config = raw
	p.AccessMode = next.AccessMode
	return nil
}
func (p *process) apply(ctx context.Context, raw []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	data, err := json.Marshal(map[string]string{"payload": string(raw)})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, p.Endpoint+"/configs?force=true", bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.Secret)
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("热重载失败 · HTTP %d", resp.StatusCode)
	}
	return p.ready(ctx)
}
