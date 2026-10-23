package instagram

import (
	"encoding/json"
	"testing"
)

// juntarEntradas junta as entries de vários corpos num só, como a Meta faz com contas de escritórios diferentes.
func juntarEntradas(t *testing.T, corpos ...[]byte) []byte {
	t.Helper()
	var todas []json.RawMessage
	for _, corpo := range corpos {
		var n struct {
			Entry []json.RawMessage `json:"entry"`
		}
		if err := json.Unmarshal(corpo, &n); err != nil {
			t.Fatal(err)
		}
		todas = append(todas, n.Entry...)
	}
	junto, err := json.Marshal(map[string]any{"object": "instagram", "entry": todas})
	if err != nil {
		t.Fatal(err)
	}
	return junto
}
