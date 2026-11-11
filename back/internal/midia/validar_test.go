package midia

import (
	"errors"
	"testing"
)

// Spec 005, cenário 5: tipo e tamanho por canal.
func TestValidar(t *testing.T) {
	casos := []struct {
		nome, canal, tipo, mime string
		tamanho                 int64
		aceita                  bool
	}{
		{"wa pdf 100 MB", CanalWhatsApp, TipoDocumento, "application/pdf", 100 * mb, true},
		{"wa pdf acima de 100 MB", CanalWhatsApp, TipoDocumento, "application/pdf", 100*mb + 1, false},
		{"wa docx", CanalWhatsApp, TipoDocumento, "application/vnd.openxmlformats-officedocument.wordprocessingml.document", mb, true},
		{"wa zip qualquer", CanalWhatsApp, TipoDocumento, "application/zip", mb, false},
		{"wa png 5 MB", CanalWhatsApp, TipoImagem, "image/png", 5 * mb, true},
		{"wa png acima de 5 MB", CanalWhatsApp, TipoImagem, "image/png", 5*mb + 1, false},
		{"wa gif", CanalWhatsApp, TipoImagem, "image/gif", mb, false},
		{"wa mp4 16 MB", CanalWhatsApp, TipoVideo, "video/mp4", 16 * mb, true},
		{"wa webm", CanalWhatsApp, TipoVideo, "video/webm", mb, false},
		{"wa voz ogg", CanalWhatsApp, TipoAudio, "audio/ogg", mb, true},
		{"ig pdf 25 MB", CanalInstagram, TipoDocumento, "application/pdf", 25 * mb, true},
		{"ig docx", CanalInstagram, TipoDocumento, "application/msword", mb, false},
		{"ig imagem 8 MB", CanalInstagram, TipoImagem, "image/jpeg", 8 * mb, true},
		{"ig imagem acima de 8 MB", CanalInstagram, TipoImagem, "image/jpeg", 8*mb + 1, false},
		{"ig video 25 MB", CanalInstagram, TipoVideo, "video/webm", 25 * mb, true},
		{"ig voz m4a", CanalInstagram, TipoAudio, "audio/mp4", mb, true},
		{"canal desconhecido", "telegram", TipoImagem, "image/png", 1, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			err := Validar(c.canal, c.tipo, c.mime, c.tamanho)
			var recusada *RecusadaError
			if c.aceita != (err == nil) || (err != nil && !errors.As(err, &recusada)) {
				t.Fatalf("Validar = %v, aceita esperado %v", err, c.aceita)
			}
		})
	}
}

// O tipo vem dos bytes: o nome só escolhe o Office dentro da família que os bytes provaram.
func TestDetectar(t *testing.T) {
	ole := append([]byte{}, assinaturaOLE...)
	casos := []struct {
		nome  string
		dados []byte
		quer  string
	}{
		{"x.pdf", []byte("%PDF-1.7\n"), "application/pdf"},
		{"foto.pdf", []byte("\x89PNG\r\n\x1a\n0000"), "image/png"},
		{"x.docx", []byte("PK\x03\x04restodozip"), "application/vnd.openxmlformats-officedocument.wordprocessingml.document"},
		{"x.zip", []byte("PK\x03\x04restodozip"), "application/zip"},
		{"x.xls", ole, "application/vnd.ms-excel"},
		{"x.exe", ole, "application/octet-stream"},
		{"nota.txt", []byte("olá, tudo bem?"), "text/plain"},
		{"x.m4a", []byte("\x00\x00\x00\x20ftypM4A \x00\x00"), "video/mp4"},
		{"x.ogg", []byte("OggS\x00\x02"), "audio/ogg"},
		{"x.jpg", []byte("<html><script>"), "text/html"},
	}
	for _, c := range casos {
		if got := detectar(c.dados, c.nome); got != c.quer {
			t.Errorf("detectar(%q) = %q, quero %q", c.nome, got, c.quer)
		}
	}
}

func TestNomeSeguro(t *testing.T) {
	casos := map[string]string{
		"../../etc/passwd":          "passwd",
		`C:\Users\ana\contrato.pdf`: "contrato.pdf",
		"a\"b\r\nc.pdf":             "abc.pdf",
		"":                          "",
	}
	for entrada, quer := range casos {
		if got := nomeSeguro(entrada); got != quer {
			t.Errorf("nomeSeguro(%q) = %q, quero %q", entrada, got, quer)
		}
	}
}
