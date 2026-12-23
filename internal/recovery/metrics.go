package recovery

import "context"

type Metrics struct {
	Contacted               int64    `json:"contacted"`
	Resolved                int64    `json:"resolved"`
	RescuedPercent          *float64 `json:"rescued_percent"`
	OnTime                  int64    `json:"on_time"`
	Late                    int64    `json:"late"`
	UnknownTime             int64    `json:"unknown_time"`
	Opened                  int64    `json:"opened"`
	Responded               int64    `json:"responded"`
	VerifiedRecovery        int64    `json:"verified_recovery"`
	Unresolved              int64    `json:"unresolved"`
	MedianResolutionSeconds *float64 `json:"median_resolution_seconds"`
	RecoveryProxy           *float64 `json:"recovery_proxy"`
	// Carrier delivery outcomes and complete intervention costs are unavailable.
	Delivered     *int64   `json:"delivered"`
	CostPerRescue *float64 `json:"cost_per_rescue"`
}

func (r Runner) Metrics(ctx context.Context, tenant string) (Metrics, error) {
	var m Metrics
	e := r.DB.QueryRow(ctx, `WITH cases AS(
 SELECT s.*,eco.delivered,eco.cost_paise, EXISTS(SELECT 1 FROM relay_turns t WHERE t.tenant=s.tenant AND t.ndr=s.ndr) responded,
  proof.resolved_at, proof.verified
 FROM relay_sessions s LEFT JOIN relay_economics eco USING(tenant,ndr)
 LEFT JOIN LATERAL (
 SELECT min(c.checked_at) AS resolved_at,
 min(c.checked_at) FILTER(WHERE o.action IN ('address','reattempt','payment-mode')) AS verified
 FROM relay_operations o JOIN relay_checks c ON c.operation=o.id
 WHERE o.tenant=s.tenant AND o.ndr=s.ndr AND o.awb=s.awb AND o.action<>'opt-out'
 AND c.outcome='applied' AND o.state='accepted' AND NOT EXISTS(SELECT 1 FROM relay_checks bad WHERE bad.operation=o.id AND bad.outcome='conflict')
 ) proof ON true WHERE s.tenant=$1
 )
 SELECT count(*) FILTER(WHERE opened_at BETWEEN attempted_at AND attempted_at+interval '30 minutes'),
 count(*) FILTER(WHERE opened_at>attempted_at+interval '30 minutes'),
 count(*) FILTER(WHERE attempted_at IS NULL OR attempted_at>opened_at),
 count(*),count(*) FILTER(WHERE responded),count(*) FILTER(WHERE verified IS NOT NULL),
 count(resolved_at),count(*) FILTER(WHERE resolved_at IS NULL),
 percentile_cont(0.5) WITHIN GROUP(ORDER BY extract(epoch FROM resolved_at-coalesce(attempted_at,opened_at))) FILTER(WHERE resolved_at IS NOT NULL AND resolved_at>=coalesce(attempted_at,opened_at))
 ,
 CASE WHEN count(*)>0 AND count(cost_paise)=count(*) THEN count(*) FILTER (WHERE delivered AND verified IS NOT NULL) END,
 CASE WHEN count(cost_paise)=count(*) THEN sum(cost_paise)::float8/100/nullif(count(*) FILTER(WHERE delivered AND verified IS NOT NULL),0) END
 FROM cases`, tenant).Scan(&m.OnTime, &m.Late, &m.UnknownTime, &m.Opened, &m.Responded, &m.VerifiedRecovery, &m.Resolved, &m.Unresolved, &m.MedianResolutionSeconds, &m.Delivered, &m.CostPerRescue)
	if e == nil && m.Opened > 0 {
		// Contact means a simulated chat opening, not proof of a read.
		m.Contacted = m.Opened
		if m.Delivered != nil {
			percent := 100 * float64(*m.Delivered) / float64(m.Opened)
			m.RescuedPercent = &percent
		}
		v := float64(m.VerifiedRecovery) / float64(m.Opened)
		m.RecoveryProxy = &v
	}
	return m, e
}
