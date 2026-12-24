package evalapi

import "testing"

// Raw generator labels include delivery edits assigned to an unrelated taxi
// scenario. Keep the entire batch, including contradictions, and fail loudly
// on every off-label operation. Run once with -bench Blind21 -benchtime=1x.
func BenchmarkBlind21(b *testing.B) {
	for b.Loop() {
		runCompoundBatch(b, "m21", "blind", "390553b99914d140a8765845dfc3d701a8d045b3501b26aec1c433b334d5fb5d", 80)
	}
}
