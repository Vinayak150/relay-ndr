package recovery

const QueueSQL = `SELECT s.case_id::text,s.version,operator_id,
 CASE WHEN (snapshot->>'OptedOut')::boolean THEN 'suppressed'
 WHEN (snapshot->>'Taken')::boolean THEN 'human'
 WHEN (snapshot->>'Closed')::boolean THEN 'closed' ELSE 'auto' END,
 coalesce(o.action,'-'),coalesce(o.state,'-'),coalesce(proof.outcome,'-'),
 CASE WHEN proof.outcome='conflict' THEN 'Conflicting receipt. Review'
 WHEN proof.outcome='applied' THEN 'Change verified'
 WHEN o.state='sending' THEN 'In flight. Do not resend'
 WHEN o.state='review' AND o.attempts=0 THEN 'Held before dispatch'
 WHEN o.state IN ('uncertain','accepted','review') THEN 'Unverified. Check carrier'
 WHEN o.state='rejected' THEN 'Carrier refused change'
 WHEN o.state='pending' THEN 'Queued'
 ELSE '-' END AS advice,coalesce(nullif(snapshot->>'Language',''),'en')
 FROM relay_sessions s
 LEFT JOIN LATERAL (SELECT id,state,attempts,action FROM relay_operations
 WHERE tenant=s.tenant AND ndr=s.ndr AND awb=s.awb AND action<>'opt-out'
 ORDER BY revision DESC LIMIT 1) o ON true
 LEFT JOIN LATERAL (SELECT outcome FROM relay_checks WHERE operation=o.id
 ORDER BY CASE outcome WHEN 'conflict' THEN 0 WHEN 'applied' THEN 1 ELSE 2 END,seq DESC LIMIT 1) proof ON true
 WHERE s.tenant=$1 ORDER BY CASE WHEN o.state IN ('review','uncertain','sending') THEN 0 ELSE 1 END,s.case_id`
