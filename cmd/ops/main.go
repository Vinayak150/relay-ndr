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
	rows, e := db.Query(ctx, recovery.QueueSQL, tenant)
	if e != nil {
		return e
	}
	defer rows.Close()
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "CASE\tVER\tOWNER\tCHAT\tACTION\tSTATE\tRECEIPT\tGUIDANCE")
	for rows.Next() {
		var id, owner, mode, action, state, proof, advice, language string
		var v int64
		if e = rows.Scan(&id, &v, &owner, &mode, &action, &state, &proof, &advice, &language); e != nil {
			return e
		}
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\n", id, v, owner, mode, action, state, proof, advice)
	}
	if e = rows.Err(); e != nil {
		return e
	}
	return w.Flush()
}
