package calculo

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// Spec 094 com o banco: grava imutável, isola tenant (404), cliente do processo, arquivo sem recalcular e anexo.

// escritorio é um tenant com uma pasta, um processo ligado a ela pelo contato e um anexo pronto para o anexador falso.
type escritorio struct {
	quem                     sessao.Identidade
	cliente, processo, anexo pgtype.UUID
}

func novoEscritorio(t *testing.T, pool *pgxpool.Pool) escritorio {
	t.Helper()
	var e escritorio
	err := pool.QueryRow(t.Context(), `WITH t AS (INSERT INTO tenants (nome) VALUES ('calc') RETURNING id),
		c AS (INSERT INTO clientes (tenant_id, nome) SELECT id, 'pasta' FROM t RETURNING tenant_id, id),
		k AS (INSERT INTO contatos (tenant_id, canal, id_externo) SELECT id, 'whatsapp', uuidv7()::text FROM t RETURNING tenant_id, id),
		cc AS (INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) SELECT c.tenant_id, c.id, k.id FROM c, k),
		p AS (INSERT INTO processos (tenant_id, numero_cnj, contato_id, ligado_por)
			SELECT tenant_id, '00012345620268260100', id, 'equipe' FROM k RETURNING id),
		m AS (INSERT INTO midias (tenant_id, mime, estado) SELECT id, 'application/pdf', 'indisponivel' FROM t RETURNING tenant_id, id),
		a AS (INSERT INTO anexos_cliente (tenant_id, cliente_id, nome, midia_id) SELECT m.tenant_id, c.id, 'x.pdf', m.id FROM m, c RETURNING id)
		SELECT (SELECT id FROM t), (SELECT id FROM c), (SELECT id FROM p), (SELECT id FROM a)`).
		Scan(&e.quem.TenantID, &e.cliente, &e.processo, &e.anexo)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

type geradorFalso struct{ vezes *int }

func (g geradorFalso) Gerar(context.Context, pgtype.UUID, string, motor.Calculo) ([]byte, string, error) {
	*g.vezes++
	return []byte("%PDF"), "application/pdf", nil
}

type anexadorFalso struct {
	id      pgtype.UUID
	cliente *pgtype.UUID
}

func (a anexadorFalso) Anexar(_ context.Context, _ sessao.Identidade, cliente, _ pgtype.UUID, _, _ string, _ []byte, _ pgtype.UUID) (pgtype.UUID, error) {
	*a.cliente = cliente
	return a.id, nil
}

func TestCalculos_GravaIsolaERefaz(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	s := NovoServico(pool, []motor.Motor{motorFalso{}}, nil, nil)
	obs := "o título fixou INPC"
	c, err := s.Calcular(t.Context(), a.quem, motor.Pedido{Tipo: "falso", ProcessoID: a.processo, Origem: "caco", Observacoes: &obs,
		Formulario: []byte(`{"modalidade":"fixo","rendimentos":[1]}`), AjustesDoCaco: []motor.Ajuste{{Campo: "indice", Para: "inpc", Trecho: obs}}})
	if err != nil {
		t.Fatal(err)
	}
	if c.ClienteID != a.cliente {
		t.Errorf("cliente = %v, quero o do processo", c.ClienteID)
	}
	lido, err := s.Obter(t.Context(), a.quem, c.ID)
	if err != nil || string(lido.Formulario) != `{"modalidade": "fixo"}` || lido.Origem != "caco" || len(lido.AjustesDoCaco) != 1 ||
		lido.Arquivos == nil || *lido.Observacoes != obs || lido.Resultado.Tipo != "falso" {
		t.Errorf("obter = %+v, %v", lido, err)
	}
	if _, err := s.Obter(t.Context(), b.quem, c.ID); !errors.Is(err, motor.ErrNaoEncontrado) {
		t.Errorf("B lendo o cálculo de A = %v, quero ErrNaoEncontrado", err)
	}
	for nome, p := range map[string]motor.Pedido{"processo": {ProcessoID: a.processo}, "cliente": {ClienteID: a.cliente}, "refaz": {RefazID: c.ID}} {
		p.Tipo, p.Formulario = "falso", []byte(`{}`)
		if _, err := s.Calcular(t.Context(), b.quem, p); !errors.Is(err, motor.ErrNaoEncontrado) {
			t.Errorf("B com %s de A = %v, quero ErrNaoEncontrado", nome, err)
		}
	}
	novo, err := s.Calcular(t.Context(), a.quem, motor.Pedido{Tipo: "falso", Formulario: []byte(`{}`), RefazID: c.ID})
	if err != nil || novo.RefazID != c.ID || novo.ID == c.ID {
		t.Fatalf("refazer = %+v, %v", novo, err)
	}
	todos, err := s.Listar(t.Context(), a.quem, motor.Filtro{})
	if err != nil || len(todos) != 2 || todos[0].ID != novo.ID {
		t.Errorf("listar A = %d itens, %v; quero o refeito primeiro", len(todos), err)
	}
	if doProcesso, _ := s.Listar(t.Context(), a.quem, motor.Filtro{ProcessoID: a.processo}); len(doProcesso) != 1 {
		t.Errorf("listar por processo = %d, quero 1", len(doProcesso))
	}
	if deB, _ := s.Listar(t.Context(), b.quem, motor.Filtro{ProcessoID: a.processo}); len(deB) != 0 {
		t.Errorf("B listando o processo de A = %d, quero 0", len(deB))
	}
}

func TestCalculos_ArquivoEAnexo(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	var vezes int
	var anexadoEm pgtype.UUID
	s := NovoServico(pool, []motor.Motor{motorFalso{}}, geradorFalso{&vezes}, anexadorFalso{id: a.anexo, cliente: &anexadoEm})
	c, err := s.Calcular(t.Context(), a.quem, motor.Pedido{Tipo: "falso", Formulario: []byte(`{}`), ProcessoID: a.processo})
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		conteudo, nome, mime, err := s.Arquivo(t.Context(), a.quem, c.ID, "pdf")
		if err != nil || string(conteudo) != "%PDF" || mime != "application/pdf" ||
			nome != "Cálculo Teste — 0001234-56.2026.8.26.0100 — "+c.CriadoEm.In(fusoDoEscritorio).Format(time.DateOnly)+".pdf" {
			t.Fatalf("arquivo = %q %q %q %v", conteudo, nome, mime, err)
		}
	}
	if _, _, _, err := s.Arquivo(t.Context(), b.quem, c.ID, "odt"); !errors.Is(err, motor.ErrNaoEncontrado) {
		t.Errorf("B baixando o de A = %v, quero ErrNaoEncontrado antes do formato", err)
	}
	if _, _, _, err := s.Arquivo(t.Context(), a.quem, c.ID, "odt"); !errors.Is(err, errFormatoInvalido) {
		t.Errorf("formato odt = %v", err)
	}
	anexo, err := s.Anexar(t.Context(), a.quem, c.ID, "pdf", pgtype.UUID{})
	if err != nil || anexo.AnexoClienteID != a.anexo || anexadoEm != a.cliente {
		t.Fatalf("anexar = %+v %v (cliente %v)", anexo, err, anexadoEm)
	}
	lido, _ := s.Obter(t.Context(), a.quem, c.ID)
	if vezes != 3 || len(lido.Arquivos) != 2 || lido.Arquivos[1].AnexoClienteID != a.anexo || lido.Arquivos[0].AnexoClienteID.Valid {
		t.Errorf("gerou %d vezes, arquivos %+v; quero 1 linha do download repetido e 1 do anexo", vezes, lido.Arquivos)
	}
	solto, _ := s.Calcular(t.Context(), a.quem, motor.Pedido{Tipo: "falso", Formulario: []byte(`{}`)})
	if _, err := s.Anexar(t.Context(), a.quem, solto.ID, "pdf", pgtype.UUID{}); !errors.Is(err, motor.ErrSemVinculo) {
		t.Errorf("anexar sem processo nem cliente = %v, quero ErrSemVinculo", err)
	}
}

func TestCalculos_IndicesDesatualizados(t *testing.T) {
	pool := poolVazio(t)
	s := NovoServico(pool, nil, nil, nil)
	if parados, ultimo, err := s.estadoDosIndices(t.Context()); err != nil || !parados || ultimo != nil {
		t.Errorf("tabela vazia = %v %v %v, quero desatualizado sem mês", parados, ultimo, err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO indices_economicos (indice, mes, valor, fonte, importado_em) VALUES
		('inpc', '2026-10-01', 0.5, 'sgs:188', now() - interval '50 days'),
		('fator_selic_taxa_legal', '2026-11-01', 1.01164156, 'sgs:29541', now() - interval '41 days')`); err != nil {
		t.Fatal(err)
	}
	if parados, ultimo, _ := s.estadoDosIndices(t.Context()); !parados || ultimo == nil || *ultimo != "2026-10" {
		t.Errorf("41 dias sem importar = %v %v, quero desatualizado e 2026-10", parados, ultimo)
	}
	s.agora = func() time.Time { return time.Now().Add(-5 * 24 * time.Hour) }
	if parados, _, _ := s.estadoDosIndices(t.Context()); parados {
		t.Error("36 dias sem importar não é desatualizado")
	}
	l, err := (leitorDoBanco{q: s.q()}).Serie(t.Context(), motor.SerieFatorSELICTL, "2026-10", "2026-11")
	if err != nil || len(l) != 1 || l["2026-11"].FloatString(8) != "1.01164156" {
		t.Errorf("série com 8 casas = %v %v", l, err)
	}
}

// O JSON segue o contrato: camelCase, UUID nulo como null, listas vazias como [].
func TestCalculos_HTTPNoFormatoDoContrato(t *testing.T) {
	pool := testebanco.Pool(t)
	a := novoEscritorio(t, pool)
	mux := http.NewServeMux()
	v := sessoesFalsas{"ana": {TenantID: a.quem.TenantID, Papel: sessao.Atendente}}
	for _, r := range RotasCalculos(v, NovoServico(pool, []motor.Motor{motorFalso{}}, nil, nil)) {
		mux.HandleFunc(r.Metodo+" "+r.Caminho, r.Handler)
	}
	st, c := pedir(t, mux, "ana", http.MethodPost, "/v1/calculos", `{"tipo":"falso","formulario":{"modalidade":"fixo"}}`)
	if arq, _ := c["arquivos"].([]any); st != http.StatusCreated || c["processoId"] != nil || c["refazId"] != nil || c["observacoes"] != nil ||
		arq == nil || c["origem"] != "tela" || c["versaoRegras"] != "2026-12-20" {
		t.Fatalf("calcular = %d %v", st, c)
	}
	if st, r := pedir(t, mux, "ana", http.MethodGet, "/v1/calculos/"+c["id"].(string), ""); st != http.StatusOK || r["id"] != c["id"] {
		t.Errorf("obter = %d %v", st, r)
	}
	st, r := pedir(t, mux, "ana", http.MethodGet, "/v1/calculos", "")
	if itens, _ := r["itens"].([]any); st != http.StatusOK || len(itens) != 1 || itens[0].(map[string]any)["destaque"] != nil {
		t.Errorf("listar = %d %v", st, r)
	}
	st, r = pedir(t, mux, "ana", http.MethodGet, "/v1/calculos/tipos", "")
	if itens, _ := r["itens"].([]any); st != http.StatusOK || len(itens) != 1 || r["indicesDesatualizados"] == nil {
		t.Errorf("tipos = %d %v", st, r)
	}
	if st, r := pedir(t, mux, "ana", http.MethodPost, "/v1/calculos/"+c["id"].(string)+"/anexar", `{"formato":"pdf"}`); st != 422 {
		t.Errorf("anexar sem vínculo = %d %v, quero 422", st, r)
	}
}
