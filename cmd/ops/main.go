// Local operator console. Trust boundary is the local database account.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"text/tabwriter"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"relay/internal/recovery"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Unable to apply command. Check configuration, ownership and the latest queue version.")
		os.Exit(1)
	}
}
func run() error {
	token := os.Getenv("TMS_API_KEY")
	if token == "" || os.Getenv("RELAY_DB") == "" {
		return recovery.ErrConflict
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, e := pgxpool.New(ctx, os.Getenv("RELAY_DB"))
	if e != nil {
		return e
	}
	defer db.Close()
	if _, e = db.Exec(ctx, recovery.Schema); e != nil {
		return e
	}
	return execute(ctx, db, recovery.TenantID(token), os.Getenv("RELAY_OPERATOR"), os.Args[1:], os.Stdout)
}

func execute(ctx context.Context, db *pgxpool.Pool, tenant, actor string, args []string, out io.Writer) error {
	if len(args) == 0 {
		return queue(ctx, db, tenant, out)
	}
	if len(args) != 3 || (args[0] != "claim" && args[0] != "release") {
		return recovery.ErrConflict
	}
	v, e := strconv.ParseInt(args[2], 10, 64)
	if e != nil {
		return e
	}
	c := recovery.Case{Tenant: tenant}
	e = db.QueryRow(ctx, "SELECT ndr,awb FROM relay_sessions WHERE tenant=$1 AND case_id=$2", tenant, args[1]).Scan(&c.NDR, &c.AWB)
	if e != nil {
		return e
	}
	if e = (recovery.Runner{DB: db}).Handoff(ctx, c, v, actor, args[0] == "claim"); e != nil {
		return e
	}
	fmt.Fprintln(out, "Ownership updated. Refresh the queue before taking another action.")
	return nil
}

// Expose no AWB, conversation text, address, credentials or operation payloads.
// Show uncertainty ahead of routine work. A receipt proves an action only.
func queue(ctx context.Context, db *pgxpool.Pool, tenant string, out io.Writer) error {
	rows, e := db.Query(ctx, `SELECT s.case_id::text,s.version,coalesce(nullif(operator_id,''),'-'),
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
 ELSE '-' END AS advice
 FROM relay_sessions s
 LEFT JOIN LATERAL (SELECT id,state,attempts,action FROM relay_operations
 WHERE tenant=s.tenant AND ndr=s.ndr AND awb=s.awb AND action<>'opt-out'
 ORDER BY revision DESC LIMIT 1) o ON true
 LEFT JOIN LATERAL (SELECT outcome FROM relay_checks WHERE operation=o.id
 ORDER BY CASE outcome WHEN 'conflict' THEN 0 WHEN 'applied' THEN 1 ELSE 2 END,seq DESC LIMIT 1) proof ON true
 WHERE s.tenant=$1 ORDER BY CASE WHEN o.state IN ('review','uncertain','sending') THEN 0 ELSE 1 END,s.case_id`, tenant)
	if e != nil {
		return e
	}
	defer rows.Close()
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "CASE\tVER\tOWNER\tCHAT\tACTION\tSTATE\tRECEIPT\tGUIDANCE")
	for rows.Next() {
		var id, owner, mode, action, state, proof, advice string
		var v int64
		if e = rows.Scan(&id, &v, &owner, &mode, &action, &state, &proof, &advice); e != nil {
			return e
		}
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\n", id, v, owner, mode, action, state, proof, advice)
	}
	if e = rows.Err(); e != nil {
		return e
	}
	return w.Flush()
}
