package measure

import (
	"context"
	"fmt"
	"hash/fnv"
	"log"
	"maps"
	"slices"
	"time"
)

// ActiveMeasurementASNs returns the number of active measurement agents per ASN,
// along with a version that changes whenever the returned counts change.
//
// The result is a lazily refreshed snapshot: the first call after the TTL
// expires queries the database, while calls within the TTL reuse the previous
// snapshot. On query failure the previous snapshot is kept.
func (s *MeasurementStore) ActiveMeasurementASNs() (map[string]int, uint64) {
	if snap := s.contributors.Load(); snap != nil && time.Since(snap.builtAt) < contributorSnapshotTTL {
		return snap.counts, snap.version
	}

	s.contributorRefresh.Lock()
	defer s.contributorRefresh.Unlock()

	// Another caller may have refreshed while we waited for the lock.
	if snap := s.contributors.Load(); snap != nil && time.Since(snap.builtAt) < contributorSnapshotTTL {
		return snap.counts, snap.version
	}

	counts, err := s.queryActiveMeasurementASNs(context.Background())
	if err != nil {
		log.Println("measurement: active ASN query failed:", err)
		if snap := s.contributors.Load(); snap != nil {
			return snap.counts, snap.version
		}
		return nil, 0
	}

	version := hashContributors(counts)
	s.contributors.Store(&contributorSnapshot{
		counts:  counts,
		version: version,
		builtAt: time.Now(),
	})
	return counts, version
}

func (s *MeasurementStore) queryActiveMeasurementASNs(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `
        SELECT asn, COUNT(*)
        FROM peers
        WHERE disabled = 0
          AND last_seen IS NOT NULL
          AND last_probed IS NOT NULL
          AND last_seen >= last_probed
        GROUP BY asn`)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	counts := make(map[string]int)
	for rows.Next() {
		var asn string
		var count int
		if err := rows.Scan(&asn, &count); err != nil {
			return nil, err
		}
		counts[asn] = count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return counts, nil
}

func hashContributors(counts map[string]int) uint64 {
	h := fnv.New64a()
	for _, asn := range slices.Sorted(maps.Keys(counts)) {
		_, _ = fmt.Fprintf(h, "%s=%d;", asn, counts[asn])
	}
	return h.Sum64()
}
