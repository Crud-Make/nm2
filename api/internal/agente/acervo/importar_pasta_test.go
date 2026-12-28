package acervo

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type importadorFalso struct{ solta chan struct{} }

func (f importadorFalso) ImportarPasta(context.Context, pgtype.UUID, string) (drive.ResultadoPasta, error) {
	<-f.solta
	return drive.ResultadoPasta{}, drive.ErrSemAcesso
}

func TestImportarPastaUmaVezEAvisaSemAcesso(t *testing.T) {
	f := importadorFalso{solta: make(chan struct{})}
	avisos := make(chan string, 1)
	i := &importacao{imp: f, situacao: func(context.Context, pgtype.UUID) string { return "conta@escritorio" },
		avisar: func(_ context.Context, _ sessao.Identidade, txt string) error { avisos <- txt; return nil }}
	p := equipe.Pedido{Quem: sessao.Identidade{TenantID: pgtype.UUID{Valid: true, Bytes: [16]byte{1}}}}
	c := ia.Chamada{Nome: ImportarPastaDrive.Nome, Entrada: json.RawMessage(`{"pasta":"https://drive.google.com/drive/folders/1AbCdEfGhIjKlMnOpQrStUvWxYz"}`)}
	if r := i.chamar(context.Background(), c, p); !strings.HasPrefix(r.Conteudo, "Comecei") {
		t.Fatalf("primeira chamada: %q", r.Conteudo)
	}
	if r := i.chamar(context.Background(), c, p); !strings.Contains(r.Conteudo, "já está em andamento") {
		t.Fatalf("repetida: %q", r.Conteudo)
	}
	close(f.solta)
	if a := <-avisos; !strings.Contains(a, "compartilhada") || !strings.Contains(a, "conta@escritorio") {
		t.Fatalf("aviso: %q", a)
	}
}

// Importação que não trouxe tudo não se diz concluída: diz o que falta e pede o link de novo.
func TestTextoDaImportacaoDizOQueFalta(t *testing.T) {
	r := drive.ResultadoPasta{Nome: "Casos", Encontrados: 2100, Importados: 2000, JaTinha: 100}
	if txt := (&importacao{}).texto(t.Context(), pgtype.UUID{}, "x", r, nil); !strings.Contains(txt, "concluída") {
		t.Fatalf("inteira: %q", txt)
	}
	r.Resta, r.NaoVieram = true, 2
	txt := (&importacao{}).texto(t.Context(), pgtype.UUID{}, "x", r, nil)
	for _, quer := range []string{"feita em parte", "não entregou 2 agora", "Ainda há arquivos por importar"} {
		if !strings.Contains(txt, quer) {
			t.Fatalf("falta %q em %q", quer, txt)
		}
	}
}
