package main

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// driveComFAQ devolve sempre o mesmo documento.
type driveComFAQ struct {
	acervo.LeitorDrive
	d drive.Documento
}

func (f driveComFAQ) LerDocumento(context.Context, sessao.Identidade, string, int) (drive.Documento, error) {
	return f.d, nil
}

// A correção do Caco já gravada na FAQ que cita tarefa de espaço privado só chega a quem vê a tarefa, na busca e no
// ler_documento; as outras correções e fontes, a todos.
func TestCorrecoesDoCaco_EspacoPrivado(t *testing.T) {
	pool := testebanco.Pool(t)
	tenant, ana := escritorioDoClickUp(t, pool)
	tarefaImportada(t, pool, tenant, ana, "86adx58y4") // "Pedir CNIS da Maria"
	membro, fora := atendente(t, pool, tenant), atendente(t, pool, tenant)
	gravarTeste(t, pool, `UPDATE espacos SET privado = true WHERE tenant_id = $1`, tenant)
	gravarTeste(t, pool, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $2 FROM espacos WHERE tenant_id = $1 AND privado`,
		tenant, membro.UsuarioID)
	citada := "Pergunta: e o pedir CNIS da Maria? Resposta: vence sexta"
	buscar := semCorrecaoPrivada(pool, func(context.Context, pgtype.UUID, pgtype.UUID, string, int) (conhecimento.Resultado, error) {
		return conhecimento.Resultado{Itens: []conhecimento.Trecho{{Fonte: conhecimento.FonteCorrecoes, Conteudo: citada},
			{Fonte: conhecimento.FonteCorrecoes, Conteudo: "Pergunta: prazo? Resposta: 15 dias"}, {Fonte: "Manual", Conteudo: citada}}}, nil
	})
	ler := leitorSemCorrecaoPrivada{driveComFAQ{d: drive.Documento{Nome: conhecimento.FonteCorrecoes, Texto: citada}}, pool}
	for _, c := range []struct {
		nome string
		ctx  context.Context
		quem sessao.Identidade
		ve   bool
	}{
		{"admin", nil, sessao.Identidade{TenantID: tenant, UsuarioID: ana, Papel: sessao.Admin}, true},
		{"gestor", nil, sessao.Identidade{TenantID: tenant, Papel: sessao.Gestor}, true},
		{"membro", nil, membro, true},
		{"de fora", nil, fora, false},
		{"sem marca de quem pergunta", t.Context(), sessao.Identidade{TenantID: tenant}, false},
	} {
		if c.ctx == nil {
			c.ctx = comVisao(t.Context(), c.quem)
		}
		r, err := buscar(c.ctx, tenant, pgtype.UUID{}, "", 8)
		if quer := map[bool]int{true: 3, false: 2}[c.ve]; err != nil || len(r.Itens) != quer {
			t.Errorf("%s: busca = %+v, %v", c.nome, r.Itens, err)
		}
		if _, err := ler.LerDocumento(c.ctx, c.quem, "x", 1); (err == nil) != c.ve || !c.ve && !errors.Is(err, drive.ErrDocumentoSemAcesso) {
			t.Errorf("%s: ler_documento = %v", c.nome, err)
		}
	}
}
