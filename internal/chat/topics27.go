package chat

import (
	_ "embed"
	"encoding/json"
	"strings"
	"unicode"
)

// Learned from the training partitions only. See evaluation/m27.
//
//go:embed topics27.json
var topicData []byte
var concepts map[string]map[string]float64

func init() {
	if err := json.Unmarshal(topicData, &concepts); err != nil {
		panic(err)
	}
	topicData = nil
}

// Each topic competes to explain the utterance. Time words shared with
// delivery cannot independently establish an unrelated task. For a given
// topic take the best nonoverlapping cover by unigrams and ordered pairs.
// This is a veto only, never evidence of authorization.
func competingTask(t string) bool {
	if len(t) > 2400 {
		return false
	}
	w := strings.FieldsFunc(strings.ToLower(t), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsNumber(r) })
	if len(w) < 3 {
		return false
	}
	rows := map[string][]float64{}
	seen := map[string]bool{}
	for i, v := range w {
		for size := 1; size <= 2 && size <= i+1; size++ {
			key := v
			if size == 2 {
				key = w[i-1] + " " + v
			}
			if seen[key] {
				continue
			}
			seen[key] = true
			features := concepts[key]
			for topic, weight := range features {
				if rows[topic] == nil {
					rows[topic] = make([]float64, 2*len(w))
				}
				rows[topic][2*i+size-1] = weight
			}
		}
	}
	best := 0.
	for _, edges := range rows {
		a, b := 0., 0.
		for i := range w {
			a, b = b, max(b+edges[2*i], a+edges[2*i+1])
		}
		best = max(best, b)
	}
	return best >= 2.4
}
