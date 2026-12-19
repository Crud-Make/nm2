package conhecimento

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
)

func TestIDsDoClickUp(t *testing.T) {
	casos := map[string][]string{
		"o que aconteceu na 86adx58y4?":                            {"86adx58y4"},
		"veja https://app.clickup.com/t/17tkhj545cb e 86akgu78y":   {"17tkhj545cb", "86akgu78y"},
		"https://app.clickup.com/t/9011234567/86adx58y4 86adx58y4": {"86adx58y4"},
		"processo 0001234-56.2024.8.26.0100 do cliente":            nil, // só dígitos
		"honorários do Joaquim Silveira":                           nil, // só letras
		"ID 86ADX58Y4 em maiúsculas":                               nil,
		"curto ab1 e longo abcdef1234567":                          nil,
	}
	for pergunta, quer := range casos {
		if got := IDsDoClickUp(pergunta); !slices.Equal(got, quer) {
			t.Errorf("%q: %v, quer %v", pergunta, got, quer)
		}
	}
}

// Spec 091: o ID no meio do texto, com cosseno 0 (o falso dá vetores ortogonais), volta pela busca literal, no tenant
// e fora do atendimento quando o material é interno.
func TestBuscar_IDDoClickUpComCossenoBaixo(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	texto := "[Tarefa 86adx58y4] Recurso do cliente\nHonorários combinados; ver https://app.clickup.com/t/86adx58y4 no histórico."
	fonte := b.indexada(t, b.a, "espacos/12/006.md", tipoDocumento, texto)
	r, err := b.s.Buscar(ctx, tenant, "", "o que aconteceu na 86adx58y4?", 5, false)
	if err != nil || len(r.Itens) != 1 || !strings.Contains(r.Itens[0].Conteudo, "86adx58y4") || r.Itens[0].Nota != 1 {
		t.Fatalf("itens = %+v (%v)", r.Itens, err)
	}
	var acertos int
	var fontes []pgtype.UUID
	var melhor float32
	if err := b.pool.QueryRow(ctx, `SELECT acertos, fonte_ids, melhor_nota FROM consultas_conhecimento WHERE tenant_id = $1`,
		tenant).Scan(&acertos, &fontes, &melhor); err != nil || acertos != 1 || len(fontes) != 1 || fontes[0] != fonte || melhor != 1 {
		t.Fatalf("consulta gravada: acertos=%d fontes=%v melhor=%v (%v)", acertos, fontes, melhor, err)
	}
	if r, err := b.s.Buscar(ctx, b.b.TenantID, "", "86adx58y4", 5, true); err != nil || len(r.Itens) != 0 {
		t.Fatalf("outro escritório achou o ID: %+v %v", r.Itens, err)
	}
	if err := b.s.DefinirFontesDoAgente(ctx, tenant, agente.PapelAtendimento, []pgtype.UUID{fonte}); err != nil {
		t.Fatal(err)
	}
	if r, err := b.s.Buscar(ctx, tenant, agente.PapelAtendimento, "86adx58y4", 5, true); err != nil || len(r.Itens) != 1 {
		t.Fatalf("atendimento não achou o material vinculado: %+v %v", r.Itens, err)
	}
}

func TestBuscar_IDInternoNaoChegaAoAtendimento(t *testing.T) {
	b := novaBase(t)
	ctx, tenant := t.Context(), b.a.TenantID
	f, err := b.s.Criar(ctx, b.a, "E-mail interno", tipoDocumento, "Honorários da tarefa 17tkhj545cb, só da equipe.")
	if err != nil {
		t.Fatal(err)
	}
	var interno pgtype.UUID
	if err := interno.Scan(f.ID); err != nil {
		t.Fatal(err)
	}
	if err := b.s.Indexar(ctx, tenant, interno); err != nil {
		t.Fatal(err)
	}
	if _, err := b.pool.Exec(ctx, `INSERT INTO fontes_agente (tenant_id, agente_id, fonte_id)
		SELECT $1, id, $2 FROM agentes WHERE tenant_id = $1 AND papel = 'atendimento'`, tenant, interno); err != nil {
		t.Fatal(err)
	}
	if r, err := b.s.Buscar(ctx, tenant, agente.PapelAtendimento, "17tkhj545cb", 5, true); err != nil || len(r.Itens) != 0 {
		t.Fatalf("atendimento recebeu material interno pelo ID: %+v %v", r.Itens, err)
	}
	if r, err := b.s.Buscar(ctx, tenant, "", "17tkhj545cb", 5, true); err != nil || len(r.Itens) != 1 {
		t.Fatalf("a equipe perdeu o material interno: %+v %v", r.Itens, err)
	}
}

// Spec 091, item 2: o achado por palavra entra pela posição no RRF, mesmo com cosseno abaixo do limiar.
func TestBuscar_PorPalavraComCossenoBaixoNaoECortado(t *testing.T) {
	b := novaBase(t)
	b.indexada(t, b.a, "Ficha", tipoDocumento, "Honorários do Joaquim Silveira, pagos em março.")
	r, err := b.s.Buscar(t.Context(), b.a.TenantID, "", "Joaquim", 5, true)
	if err != nil || len(r.Itens) != 1 || r.Itens[0].Nota >= Limiar {
		t.Fatalf("itens = %+v (%v)", r.Itens, err)
	}
}

// A menção vai ao topo marcada, a cópia dela na híbrida (mesmo conteúdo normalizado) não repete e o corte é no limite.
func TestComMencoes(t *testing.T) {
	m := Trecho{Conteudo: "Pacientes com covid19.", Nota: 1, Fonte: "a", Mencao: true}
	r := Resultado{Itens: []Trecho{{Conteudo: "pacientes  com COVID19.", Nota: 0.9, Fonte: "b"}, {Conteudo: "x", Nota: 0.8},
		{Conteudo: "y", Nota: 0.7}}, Limiar: Limiar}
	got := comMencoes([]Trecho{m}, r, 2)
	if len(got.Itens) != 2 || got.Itens[0] != m || got.Itens[1].Conteudo != "x" || got.Itens[1].Mencao ||
		got.MelhorNota == nil || *got.MelhorNota != 1 {
		t.Fatalf("resultado = %+v", got)
	}
	if sem := comMencoes(nil, r, 2); len(sem.Itens) != 3 || sem.MelhorNota != nil {
		t.Fatalf("sem menção mudou a híbrida: %+v", sem)
	}
}
