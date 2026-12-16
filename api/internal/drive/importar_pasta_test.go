package drive

import "testing"

func TestExtrairIDPasta(t *testing.T) {
	const id = "16yTY6GP_KmxQxeR7G2kjrjgmBiSI4i3N"
	casos := map[string]bool{
		"https://drive.google.com/drive/folders/" + id + "?usp=sharing": true,
		"https://drive.google.com/drive/u/0/folders/" + id:              true,
		"https://drive.google.com/open?id=" + id:                        true,
		"https://example.com/drive/folders/" + id:                       false,
		"https://drive.google.com/drive/my-drive":                       false,
	}
	for link, ok := range casos {
		got, achou := ExtrairIDPasta(link)
		if achou != ok || (ok && got != id) {
			t.Errorf("%s: %q %v", link, got, achou)
		}
	}
}
