// SPDX-License-Identifier: AGPL-3.0-only

package proxy

import (
	"context"
)

// Measure probes each distinct member once. Progress runs on the caller's goroutine.
func Measure(ctx context.Context, names []Member, probe func(context.Context, Member) int, progress func(int, int)) (map[Member]int, error) {
	seen := map[Member]bool{}
	unique := []Member{}
	for _, n := range names {
		if n != "" && !seen[n] {
			seen[n] = true
			unique = append(unique, n)
		}
	}
	type measurement struct {
		name  Member
		delay int
	}
	jobs := make(chan Member, len(unique))
	answers := make(chan measurement, len(unique))
	for _, n := range unique {
		jobs <- n
	}
	close(jobs)
	for range min(len(unique), 6) {
		go func() {
			for n := range jobs {
				if ctx.Err() != nil {
					return
				}
				answers <- measurement{n, probe(ctx, n)}
			}
		}()
	}
	results := map[Member]int{}
	for i := range unique {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case v := <-answers:
			results[v.name] = v.delay
		}
		if progress != nil {
			progress(i+1, len(unique))
		}
	}
	return results, ctx.Err()
}
