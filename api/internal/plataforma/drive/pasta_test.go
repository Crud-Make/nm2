package drive

import "testing"

func TestImportavel(t *testing.T) {
	casos := []struct {
		a    Arquivo
		quer bool
	}{
		{Arquivo{Mime: "application/pdf", Tamanho: "1000"}, true},
		{Arquivo{Mime: "application/pdf", Tamanho: "209715201"}, false}, // 200 MB + 1
		{Arquivo{Mime: "application/vnd.google-apps.document"}, true},
		{Arquivo{Mime: "application/vnd.google-apps.spreadsheet"}, true},
		{Arquivo{Mime: "application/vnd.google-apps.form"}, false},
		{Arquivo{Mime: "application/vnd.google-apps.shortcut"}, false},
		{Arquivo{Mime: "application/zip"}, true}, // sem tamanho: corta no download
		{Arquivo{Mime: "application/vnd.google-apps.drawing"}, true},
	}
	for _, c := range casos {
		if got := c.a.Importavel(); got != c.quer {
			t.Errorf("%s %s: %v, quer %v", c.a.Mime, c.a.Tamanho, got, c.quer)
		}
	}
}
