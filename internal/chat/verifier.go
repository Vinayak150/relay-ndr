package chat

import (
	"math"
	"math/rand"
	"relay/internal/tms"
	"sort"
	"strings"
	"time"
)

// Offline pair verifier. Learn relative support for each candidate action
// against abstention and incompatible actions using multiclass log loss.
var classes = [...]string{"hold", "stop", "pay", "morning", "afternoon", "evening", "cancel"}

type logits [len(classes)]float64
type Verifier struct{ weights map[string]*logits }
type Example struct{ Last, Target string }

func terms(raw string) []string {
	v := features(raw)
	words := strings.Fields(strings.ToLower(raw))
	for i, w := range words {
		w = strings.Trim(w, ".,?!।")
		v["word:"+w] = 1
		if i > 0 {
			v["pair:"+words[i-1]+" "+w] = 1
		}
	}
	keys := []string{"bias"}
	for k := range v {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func (v *Verifier) probs(keys []string) logits {
	var a logits
	scale := 1 / math.Sqrt(float64(len(keys)))
	for _, k := range keys {
		if w := v.weights[k]; w != nil {
			for j := range a {
				a[j] += w[j] * scale
			}
		}
	}
	sum := 0.0
	for j := range a {
		a[j] = math.Exp(a[j])
		sum += a[j]
	}
	for j := range a {
		a[j] /= sum
	}
	return a
}
func TrainVerifier(rows []Example) *Verifier {
	v := &Verifier{map[string]*logits{}}
	xs := make([][]string, len(rows))
	rng := rand.New(rand.NewSource(153))
	for i, row := range rows {
		xs[i] = terms(row.Last)
		for _, k := range xs[i] {
			if v.weights[k] == nil {
				v.weights[k] = new(logits)
			}
		}
	}
	for epoch := 0; epoch < 24; epoch++ {
		for _, i := range rng.Perm(len(xs)) {
			x := xs[i]
			grad := v.probs(x)
			for j, c := range classes {
				if c == rows[i].Target {
					grad[j]--
				}
			}
			step := 0.85 / math.Sqrt(float64(len(x))*(1+float64(epoch)/8))
			for _, k := range x {
				for j := range grad {
					v.weights[k][j] -= step * grad[j]
				}
			}
		}
	}
	return v
}
func (v *Verifier) candidate(text string) string {
	p := v.probs(terms(text))
	best := 0
	for j := range p {
		if p[j] > p[best] {
			best = j
		}
	}
	if p[best] < 0.40 || p[best]-p[0] < 0.12 || classes[best] == "cancel" {
		return "hold"
	}
	return classes[best]
}

// SelectiveTurn runs in the synthetic harness only. The callback sees no
// session, identifiers or expected action. It cannot issue a carrier command.
func (s *Session) SelectiveTurn(raw string, now time.Time, v *Verifier, infer func() (Frame, bool)) Reply {
	old := s.Pending
	before := *s
	r := s.Turn(raw, now, nil)
	if old == nil || old.Action != "reattempt" || old.Revision == 0 || r.Decision != nil || s.Closed || s.OptedOut || s.Taken || s.Pending != nil || r.Kind == "payment_safety" || r.Kind == "no_promise" || len([]rune(raw)) > 500 || v == nil || infer == nil {
		return r
	}
	label := v.candidate(raw)
	if label == "hold" {
		return r
	}
	f, ok := infer()
	if !ok || f.Stance != "request" {
		return r
	}
	if label == "stop" && f.Intent == "unsubscribe" {
		out := before.ShadowTurn(raw, now, f)
		if before.OptedOut {
			*s = before
			return out
		}
		return r
	}
	return s.verifiedOffer(raw, now, old, label, f, r)
}

// Agreement can only produce a fresh confirmation, never a write.
func (s *Session) verifiedOffer(raw string, now time.Time, old *Decision, label string, f Frame, r Reply) Reply {
	text := strings.ToLower(strings.Join(strings.Fields(raw), " "))
	if requiresClarification(text) || dependency.MatchString(text) || prerequisite.MatchString(text) || uncertain(text) || paymentRisk(text) || returnIntent(text) || has(text, "refund", "discount", "address", "pincode", "landmark", "पता", "முகவரி", "already", "पहले ही", "ஏற்கனவே") || word(text, "or", "if", "या", "agar", "அல்லது") {
		return r
	}
	days, slots := scheduleParts(text, now)
	if label == "pay" && f.Intent == "prepaid" && f.Avoid == "none" && (f.Want == "none" || f.Want == old.Fields["slot"]) && len(days)+len(slots) == 0 && has(text, "prepaid", "pre-paid", "प्रीपेड", "प्रीपे", "முன்பணம்", "முன் பணம்") && has(text, "switch", "convert", "change", "बदल", "மாற்ற", "kar do", "karna") && !word(text, "no", "not", "मत", "नहीं", "வேண்டாம்") {
		return s.propose("payment-mode", map[string]string{"mode": "prepaid"})
	}
	if !window(label) || f.Intent != "delivery" || f.Want != label || label == old.Fields["slot"] || paymentIntent(text) || len(slots) != 1 || slots[0] != label || f.Avoid != "none" || len(days) > 1 || word(text, "not", "no", "nahi", "नहीं", "मत", "வேண்டாம்", "cancel") {
		return r
	}
	date := old.Fields["date"]
	if len(days) == 1 && days[0] != date || f.Day != "tomorrow" && f.Day != "inherit" || date != now.In(ist).AddDate(0, 0, 1).Format(time.DateOnly) || !tms.ValidSlot(now, date, label) {
		return r
	}
	return s.offerWindow(text, date, label, now)
}
