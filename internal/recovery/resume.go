package recovery

import (
	"context"
	"time"
)

// Resume requires a freshly authenticated case. Advance the transport version
// so an older process cannot confirm the proposal with its previous handle.
func (r Runner) Resume(ctx context.Context, c Case) (TurnResult, error) {
	v, s, err := r.load(ctx, c)
	if err != nil {
		return TurnResult{}, err
	}
	reply := s.ResumeAt(time.Now())
	if reply.Text == "" {
		return TurnResult{}, ErrConflict
	}
	tag, err := r.DB.Exec(ctx, `UPDATE relay_sessions SET version=version+1,snapshot=$5
 WHERE tenant=$1 AND ndr=$2 AND awb=$3 AND version=$4`, c.Tenant, c.NDR, c.AWB, v, s)
	if err != nil {
		return TurnResult{}, err
	}
	if tag.RowsAffected() != 1 {
		return TurnResult{}, ErrStale
	}
	return TurnResult{Version: v + 1, Language: s.Language, Reply: reply}, nil
}
