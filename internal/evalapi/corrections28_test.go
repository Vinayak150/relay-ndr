package evalapi

import "testing"

func TestCorrections28(t *testing.T) {
	runCompoundBatch(t, "m28", "corrections", "e50ff38e72f9253088ce51112300521debd8797c1b76d698c234524052996126", 48)
}
func TestTransfer28(t *testing.T) {
	runCompoundBatch(t, "m28", "transfer28", "03a608431805e37a75eb7cf29f54c6362537a0c84aedfe14bedaf35ed2fb9a9b", 48)
}
