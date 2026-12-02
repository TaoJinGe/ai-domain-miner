package store

import "context"

// MarkScoresStale flags existing scores as belonging to an older prompt while
// the user is editing a new prompt version.
func (d *DB) MarkScoresStale(ctx context.Context) error {
	_, err := d.sql.ExecContext(ctx, `UPDATE domains SET score_stale=1
		WHERE score IS NOT NULL AND score_stale=0`)
	return err
}
