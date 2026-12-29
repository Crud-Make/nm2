package chat

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type memoriaFalsa struct {
	quem  sessao.Identidade
	nomes []string
}

func (m *memoriaFalsa) Guardar(_ context.Context, quem sessao.Identidade, _ pgtype.UUID, nome string, _ *midia.Parcial) (string, Cartao) {
	m.quem, m.nomes = quem, append(m.nomes, nome)
	return "guardei " + nome, nil
}

// O arquivo do período volta à memória em nome de quem mandou, no escritório dele, e a conversa ganha a resposta.
func TestReprocessarAnexos(t *testing.T) {
	b := novoBancoChatAgente(t)
	midias, err := midia.New(b.pool, midia.Config{Dir: t.TempDir(), ChaveURL: make([]byte, 32), URLPublica: "http://teste"})
	if err != nil {
		t.Fatal(err)
	}
	aberta, err := b.q.AbrirConversaDoAgente(t.Context(), db.AbrirConversaDoAgenteParams{TenantID: b.tenantA, CriadoPor: b.ana})
	if err != nil {
		t.Fatal(err)
	}
	var arquivo pgtype.UUID
	if err := pgx.BeginFunc(t.Context(), b.pool, func(tx pgx.Tx) (err error) {
		arquivo, err = midias.GuardarAvulsa(t.Context(), tx, b.tenantA, []byte("texto"), "text/plain", "a.txt")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	// 2001 e 2002: fora do alcance dos outros testes, que dividem o banco e gravam com a data de hoje.
	for nome, em := range map[string]string{"dentro.txt": "2001-01-01 12:00Z", "fora.txt": "2002-01-01 12:00Z"} {
		b.uuid(t, `WITH m AS (INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, tipo) VALUES ($1, $2, $3, 'arquivo') RETURNING id)
			INSERT INTO chat_anexos (tenant_id, mensagem_id, caminho, nome_arquivo, mime, tamanho, sha256, criado_em)
			SELECT $1, id, $4, $5, 'text/plain', 5, 'x', $6::text::timestamptz FROM m RETURNING id`, b.tenantA, aberta.ID, b.ana, arquivo.String(), nome, em)
	}
	var mem memoriaFalsa
	if err := ReprocessarAnexos(t.Context(), b.pool, midias, &mem, "2001-01-01 00:00Z", "2001-01-02 00:00Z"); err != nil {
		t.Fatal(err)
	}
	if len(mem.nomes) != 1 || mem.nomes[0] != "dentro.txt" || mem.quem.TenantID != b.tenantA || mem.quem.UsuarioID != b.ana || mem.quem.Papel != sessao.Atendente {
		t.Fatalf("guardou %v como %+v", mem.nomes, mem.quem)
	}
	b.uuid(t, `SELECT id FROM chat_mensagens WHERE tenant_id = $1 AND conversa_id = $2 AND do_agente AND texto = 'guardei dentro.txt'`, b.tenantA, aberta.ID)
}
