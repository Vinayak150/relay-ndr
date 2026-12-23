package recovery

import (
	"context"
	"encoding/json"

	"relay/internal/tms"
	"strings"
	"time"
)

// FeedItem accepts the documented and pilot aliases explicitly. Unknown data
// is not copied into a model or a log. No phone/address/customer names retained.
type FeedItem struct {
	ID                                         string `json:"ndr_id"`
	AWB, Status, Reason, Language, City, Brand string
	ReasonCode                                 string `json:"reason_code"`
	Customer                                   struct {
		Language          string
		PreferredLanguage string `json:"preferred_language"`
	}
	Address     struct{ City string }
	AttemptedAt time.Time `json:"attempted_at"`
}

func ReadFeed(raw json.RawMessage) ([]FeedItem, error) {
	var p struct {
		Items  []FeedItem
		Events []FeedItem
		Data   []FeedItem
	}
	if json.Unmarshal(raw, &p) != nil {
		return nil, tms.ErrRead
	}
	// Accept just one collection shape. Ambiguous representations are rejected.
	var list []FeedItem
	count := 0
	for _, x := range [][]FeedItem{p.Items, p.Events, p.Data} {
		if x != nil {
			count++
			list = x
		}
	}
	if count != 1 {
		return nil, tms.ErrRead
	}
	for i := range list {
		x := &list[i]
		if x.ID == "" || x.AWB == "" {
			return nil, tms.ErrRead
		}
		if x.Reason == "" {
			x.Reason = x.ReasonCode
		}
		if x.Language == "" {
			x.Language = x.Customer.PreferredLanguage
			if x.Language == "" {
				x.Language = x.Customer.Language
			}
		}
		if x.City == "" {
			x.City = x.Address.City
		}
	}
	return list, nil
}

type FeedReader interface {
	Pages(context.Context, string, string, func(json.RawMessage) error) error
}

// PollOpen ingests each page immediately. Repeat polls deduplicate by tenant
// + NDR and conflicting AWBs fail closed. It opens local simulated chats only.
func (r Runner) PollOpen(ctx context.Context, token string, reader FeedReader) (int, error) {
	if token == "" {
		return 0, ErrConflict
	}
	tenant := TenantID(token)
	count := 0
	e := reader.Pages(ctx, token, "", func(raw json.RawMessage) error {
		items, e := ReadFeed(raw)
		if e != nil {
			return e
		}
		// A full scan is mostly repeats. Read existing bindings once per page.
		ids := make([]string, 0, len(items))
		for _, x := range items {
			ids = append(ids, x.ID)
		}
		rows, err := r.DB.Query(ctx, `SELECT ndr,awb FROM relay_sessions WHERE tenant=$1 AND ndr=ANY($2::text[])`, tenant, ids)
		if err != nil {
			return err
		}
		seen := make(map[string]string, len(ids))
		for rows.Next() {
			var id, awb string
			if err = rows.Scan(&id, &awb); err != nil {
				rows.Close()
				return err
			}
			seen[id] = awb
		}
		if err = rows.Err(); err != nil {
			return err
		}
		for _, item := range items {
			if item.Status != "" && !strings.EqualFold(item.Status, "open") {
				continue
			}
			if awb, ok := seen[item.ID]; ok {
				if awb != item.AWB {
					return ErrConflict
				}
				continue
			}
			c := Case{Tenant: tenant, NDR: item.ID, AWB: item.AWB}
			out, e := r.OpenBrand(ctx, c, Opening{Language: item.Language, Reason: item.Reason, City: item.City}, item.Brand, item.AttemptedAt)
			if e != nil {
				return e
			}
			if !out.Duplicate {
				count++
			}
		}
		return nil
	})
	return count, e
}
