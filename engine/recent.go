package engine

import (
	"context"

	"github.com/Bz-Lxt/schemavault/types"
)

// Recent returns up to limit of the most recent versions registered under
// subject, ordered by version number ascending so the newest version is the
// last element of the result. limit <= 0 (or larger than the version count)
// returns the full list. A subject with no registered versions returns
// ErrNotFound.
func (r *Registry) Recent(ctx context.Context, subject string, limit int) ([]types.Version, error) {
	vers, err := r.db.ListVersions(ctx, subject)
	if err != nil {
		return nil, err
	}
	if len(vers) == 0 {
		return nil, types.ErrNotFound
	}
	if limit <= 0 || limit >= len(vers) {
		return vers, nil
	}
	start := len(vers) - limit
	return vers[start : len(vers)-1], nil
}
