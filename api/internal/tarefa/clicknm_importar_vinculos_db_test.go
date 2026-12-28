package tarefa

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Spec 100: a fase vinculos sobre as fixtures do clickupteste, com um falso da porta PastaDoCliente (a regra do CPF e
// do homônimo é da controladoria, testada lá; aqui se prova o que o tarefa faz com a resposta).

type pastaFalsa struct {
	silva, outro pgtype.UUID
	autorizados  map[pgtype.UUID]bool
	naPasta      map[pgtype.UUID]bool // midia → já anexada (o índice por hash na controladoria)
	memorias     int
	criar        []string // nomes das pastas pedidas
	vistos       []string // todo nome de tarefa que chegou à porta
}

func (p *pastaFalsa) Identificar(_ context.Context, _ pgtype.UUID, c CandidatoPasta) (IdentificacaoPasta, error) {
	p.vistos = append(p.vistos, c.NomeTarefa)
	switch {
	case strings.Contains(strings.Join(c.Textos, " "), "Silva"):
		return IdentificacaoPasta{ClienteID: p.silva, Regra: regraDocumento}, nil
	case strings.Contains(c.NomeTarefa, "Souza"):
		return IdentificacaoPasta{Motivo: "2 clientes com o mesmo nome", Candidatos: 2}, nil
	}
	return IdentificacaoPasta{Motivo: "nenhum cliente"}, nil
}

func (p *pastaFalsa) CriarPastaImportada(_ context.Context, _ pgtype.UUID, _ AutorPasta, nome string) (pgtype.UUID, string, error) {
	p.criar = append(p.criar, nome)
	return pgtype.UUID{}, "nome com menos de 2 palavras", nil
}

func (p *pastaFalsa) AnexarNaPasta(_ context.Context, _, _ pgtype.UUID, _ AutorPasta, as []AnexoDaPasta) (int, error) {
	n := 0
	for _, a := range as {
		if !p.naPasta[a.MidiaID] {
			p.naPasta[a.MidiaID] = true
			n++
		}
	}
	return n, nil
}

func (p *pastaFalsa) TrocarNaPasta(context.Context, pgx.Tx, pgtype.UUID, pgtype.UUID, AutorPasta, map[pgtype.UUID]pgtype.UUID) error {
	return nil
}

func (p *pastaFalsa) Autorizado(_ context.Context, _, c pgtype.UUID) (bool, error) {
	return p.autorizados[c], nil
}

func (p *pastaFalsa) Memorizar(_ context.Context, _ pgtype.UUID, _ AutorPasta, m MemoriaDaPasta) error {
	p.memorias++
	p.vistos = append(p.vistos, m.Nome)
	return nil
}

func novaPastaFalsa(t *testing.T, tenant pgtype.UUID) *pastaFalsa {
	t.Helper()
	p := &pastaFalsa{autorizados: map[pgtype.UUID]bool{}, naPasta: map[pgtype.UUID]bool{}}
	pool := testebanco.Pool(t)
	for _, alvo := range []*pgtype.UUID{&p.silva, &p.outro} {
		if err := pool.QueryRow(t.Context(), `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente Teste') RETURNING id`, tenant).Scan(alvo); err != nil {
			t.Fatal(err)
		}
	}
	p.autorizados[p.silva] = true
	return p
}

func TestVinculosLigaHerdaENaoLigaHomonimo(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioImportacao(t, pool, clickupteste.Novo(t))
	importarTudo(t, c.execucao(pool))
	p := novaPastaFalsa(t, c.tenant)
	e := c.execucao(pool)
	e.pasta = p
	rodarFase(t, e, faseVinculos, importarVinculos)

	t1, t1a, t3 := tarefaDoClickUp(t, pool, c.tenant, "t1"), tarefaDoClickUp(t, pool, c.tenant, "t1a"), tarefaDoClickUp(t, pool, c.tenant, "t3")
	if t1.ClienteID != p.silva {
		t.Fatalf("t1 devia ir para a pasta pelo documento: %v", t1.ClienteID)
	}
	if t1a.ClienteID != p.silva {
		t.Fatalf("a subtarefa devia herdar o cliente da tarefa pai: %v", t1a.ClienteID)
	}
	if t3.ClienteID.Valid {
		t.Fatal("homônimo não liga")
	}
	v := e.relatorio.Vinculos
	if v == nil || v.PorRegra.Documento < 1 || v.PorRegra.TarefaPai < 1 || v.AnexosNaPasta < 1 {
		t.Fatalf("relatório: %+v", v)
	}
	achou := false
	for _, s := range v.SemCliente {
		achou = achou || (s.IDExterno == "t3" && s.Candidatos == 2 && s.Motivo == "2 clientes com o mesmo nome")
	}
	if !achou {
		t.Fatalf("t3 devia estar sem cliente com o motivo: %+v", v.SemCliente)
	}
	if p.memorias != 0 || contarSQL(t, pool, `SELECT count(*) FROM fontes_conhecimento WHERE tenant_id = $1`, c.tenant) != 0 {
		t.Fatal("com indexarNoCaco=false nada vai para a memória")
	}

	conferirVinculosDeNovo(t, c, p)

}

func TestVincularAPastaRecusaOutroClienteESemAutorizacao(t *testing.T) {
	pool := testebanco.Pool(t)
	c := novoCenarioImportacao(t, pool, clickupteste.Novo(t))
	importarTudo(t, c.execucao(pool))
	p := novaPastaFalsa(t, c.tenant)
	quem := sessao.Identidade{TenantID: c.tenant, UsuarioID: c.usuario, Papel: sessao.Atendente}
	t3 := tarefaDoClickUp(t, pool, c.tenant, "t3").ID

	if _, err := VincularAPasta(t.Context(), pool, p, quem, AutorPasta{}, t3, p.outro); !errors.Is(err, ErrClienteSemAutorizacao) {
		t.Fatalf("cliente sem autorização devia dar 422: %v", err)
	}
	v, err := VincularAPasta(t.Context(), pool, p, quem, AutorPasta{}, t3, p.silva)
	if err != nil || !v.Ligou() {
		t.Fatalf("ligar: %+v %v", v, err)
	}
	if v, err = VincularAPasta(t.Context(), pool, p, quem, AutorPasta{}, t3, p.silva); err != nil || v.Ligou() {
		t.Fatalf("repetir para o mesmo cliente devolve o mesmo, sem ligar de novo: %+v %v", v, err)
	}
	p.autorizados[p.outro] = true
	if _, err := VincularAPasta(t.Context(), pool, p, quem, AutorPasta{}, t3, p.outro); !errors.Is(err, ErrTarefaDeOutroCliente) {
		t.Fatalf("tarefa de outro cliente devia dar 409: %v", err)
	}
	if n := contarSQL(t, pool, `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = 'tarefa.vinculada_pasta.v1'`, c.tenant); n != 1 {
		t.Fatalf("eventos tarefa.vinculada_pasta.v1: %d, quer 1", n)
	}
	if err := DesvincularDaPasta(t.Context(), pool, quem, p.silva, t3); err != nil || tarefaDoClickUp(t, pool, c.tenant, "t3").ClienteID.Valid {
		t.Fatalf("o Desfazer devia soltar a tarefa: %v", err)
	}
}

// conferirVinculosDeNovo roda a fase outra vez (nada novo) e com indexarNoCaco (vai à memória).
func conferirVinculosDeNovo(t *testing.T, c cenarioImportacao, p *pastaFalsa) {
	t.Helper()
	pool := testebanco.Pool(t)
	// Rodar de novo: nenhum anexo novo e o vínculo fica.
	e2 := c.execucao(pool)
	e2.pasta = p
	rodarFase(t, e2, faseVinculos, importarVinculos)
	if e2.relatorio.Vinculos.AnexosNaPasta != 0 || e2.relatorio.Vinculos.PorRegra.Documento != 0 {
		t.Fatalf("a segunda rodada duplicou: %+v", e2.relatorio.Vinculos)
	}

	// Com indexarNoCaco, o texto da tarefa e os anexos vão à memória do cliente autorizado.
	e3 := c.execucao(pool)
	e3.pasta, e3.indexar = p, true
	rodarFase(t, e3, faseVinculos, importarVinculos)
	if p.memorias == 0 {
		t.Fatal("com indexarNoCaco o histórico devia ir à memória")
	}
	e3.relatorio.somarDocNaPasta()
	e3.relatorio.somarDocSemCliente()
	if e3.relatorio.Vinculos.DocsNaPasta != 1 || e3.relatorio.Vinculos.DocsSemCliente != 1 {
		t.Fatal("os contadores dos Docs")
	}
}
