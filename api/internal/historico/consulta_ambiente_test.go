package historico

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

// ambienteConsulta: um escritório com uma fotografia validada de referência, registros sintéticos e Fontes falsas.
type ambienteConsulta struct {
	pool              *pgxpool.Pool
	m                 *Modulo
	tenant, foto      pgtype.UUID
	e1, e2, c1, c2    pgtype.UUID
	visiveis, travado []pgtype.UUID
	validos           []pgtype.UUID
	linhas            []linhaConsulta
	ligada            bool
	auditorias        []Auditoria
}

const naoRetornadoTeste = "não retornado pela origem."

// registroSintetico cobre nulo, lista vazia, "não retornado pela origem.", data válida e texto que não é data.
func registroSintetico(i int) ItemRegistro {
	s := func(v string) *string { return &v }
	espacos := []*string{s("Jurídico"), s("Comercial"), nil, s(naoRetornadoTeste)}
	listas := []*string{s("Prazos"), s("Audiências"), s("Prazos Fatais")}
	status := []*string{s("aberta"), s("Concluída"), nil}
	resp := [][]string{nil, {}, {"Ana"}, {"Ana", "Bruno"}, {"Bruno"}}
	validacao := []*string{s("Pendente de validação operacional"), nil, s("validada")}
	it := ItemRegistro{IDExterno: fmt.Sprintf("t%03d", i), Linha: i, Espaco: espacos[i%4], Lista: listas[i%3],
		StatusHistorico: status[i%3], Responsaveis: resp[i%5], ValidacaoOperacional: validacao[i%3],
		ArquivadaHistorico: []*string{nil, s("não"), s("sim")}[i%3], CamposAusentes: []string{}}
	switch i % 3 {
	case 0:
		p := time.Date(2026, time.Month(1+i%12), 10, 12, 0, 0, 0, fusoBrasilia())
		it.PrazoEm, it.PrazoTexto = &p, s(p.Format("01/02/2006 03:04 PM")+" (America/Sao_Paulo)")
	case 1:
		it.PrazoTexto = s(naoRetornadoTeste)
	}
	soma := sha256.Sum256([]byte(it.IDExterno))
	it.HashLinha = hex.EncodeToString(soma[:])
	return it
}

func novoAmbiente(t *testing.T, n int) *ambienteConsulta {
	t.Helper()
	a := &ambienteConsulta{pool: testebanco.Pool(t), ligada: true}
	ctx := t.Context()
	for _, id := range []*pgtype.UUID{&a.e1, &a.e2, &a.c1, &a.c2} {
		if err := a.pool.QueryRow(ctx, `SELECT uuidv7()`).Scan(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := a.pool.QueryRow(ctx, `INSERT INTO tenants (nome) VALUES ('historico consulta') RETURNING id`).Scan(&a.tenant); err != nil {
		t.Fatal(err)
	}
	a.foto = a.novaFotografia(t, n, true)
	a.visiveis, a.travado, a.validos = []pgtype.UUID{a.e1}, []pgtype.UUID{a.c1}, []pgtype.UUID{a.c1, a.c2}
	a.m = New(a.pool, cifraDeTeste(t), t.TempDir(), a.fontes(), func(context.Context, pgtype.UUID) (bool, error) {
		return a.ligada, nil
	}, func(_ context.Context, _ sessao.Identidade, au Auditoria) { a.auditorias = append(a.auditorias, au) })
	return a
}

// novaFotografia grava n registros e uma permissão por perfil (i % 10); referência só se pedida.
func (a *ambienteConsulta) novaFotografia(t *testing.T, n int, referencia bool) pgtype.UUID {
	t.Helper()
	ctx := t.Context()
	var foto pgtype.UUID
	sha := fmt.Sprintf("%064x", time.Now().UnixNano())
	err := a.pool.QueryRow(ctx, `INSERT INTO fotografias_historicas (tenant_id, fonte, entidade, nome_arquivo, md5, sha256,
		tamanho_bytes, linhas, ids_distintos, caminho_original, estado, referencia)
		VALUES ($1, 'clickup', 'tarefa', 'sintetico.jsonl', $2, $3, 100, $4, $4, 'x', 'validada', $5) RETURNING id`,
		a.tenant, sha[:32], sha, n, referencia).Scan(&foto)
	if err != nil {
		t.Fatal(err)
	}
	a.linhas = nil
	for i := 1; i <= n; i++ {
		it := registroSintetico(i)
		a.linhas = append(a.linhas, linhaConsulta{item: it, conteudo: it.HashLinha})
		_, err := a.pool.Exec(ctx, `INSERT INTO registros_historicos_clickup (tenant_id, fotografia_id, id_externo, linha,
			dados, hmac_linha_original, hash_linha, espaco, lista, status_historico, responsaveis, validacao_operacional,
			arquivada_historico, prazo_texto, prazo_em) VALUES ($1,$2,$3,$4,'{}',$5,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
			a.tenant, foto, it.IDExterno, it.Linha, it.HashLinha, it.Espaco, it.Lista, it.StatusHistorico, it.Responsaveis,
			it.ValidacaoOperacional, it.ArquivadaHistorico, it.PrazoTexto, it.PrazoEm)
		if err != nil {
			t.Fatal(err)
		}
		a.permissao(t, foto, it.IDExterno, i%10)
	}
	return foto
}

// permissao por perfil: 0, 1 e 9 visíveis à equipe (espaço e1, área juridico); os outros escondem por uma dimensão só.
func (a *ambienteConsulta) permissao(t *testing.T, foto pgtype.UUID, id string, perfil int) {
	t.Helper()
	if perfil == 8 {
		return // sem linha de permissão: restrito
	}
	esp, espID, area, areas, cli, cliID, dir, restrita, revisar := "liberada_admin", pgtype.UUID{}, "liberada_admin",
		[]string{}, "liberada_admin", pgtype.UUID{}, "liberada_admin", false, false
	switch perfil {
	case 1:
		esp, espID = "identificada", a.e1
	case 2:
		esp, espID = "identificada", a.e2
	case 3:
		area, areas = "identificada", []string{"comercial"}
	case 4:
		area = "nao_identificada"
	case 5:
		cli, cliID = "identificada", a.c1
	case 6:
		dir, restrita = "identificada", true
	case 7:
		revisar = true
	case 9:
		cli, cliID, area, areas = "identificada", a.c2, "identificada", []string{"juridico"}
	}
	_, err := a.pool.Exec(t.Context(), `INSERT INTO permissoes_registros_historicos (tenant_id, fotografia_id, id_externo,
		espaco_estado, espaco_id, area_estado, areas, cliente_estado, cliente_id, direcao_estado, restrita_direcao, a_revisar)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, a.tenant, foto, id, esp, espID, area, areas, cli, cliID, dir, restrita, revisar)
	if err != nil {
		t.Fatal(err)
	}
}

func (a *ambienteConsulta) fontes() Fontes {
	return Fontes{
		EspacosVisiveis:  func(context.Context, sessao.Identidade) ([]pgtype.UUID, error) { return a.visiveis, nil },
		ClientesTravados: func(context.Context, pgtype.UUID) ([]pgtype.UUID, error) { return a.travado, nil },
		ClientesValidos:  func(context.Context, pgtype.UUID) ([]pgtype.UUID, error) { return a.validos, nil },
		TarefasDoMapa: func(context.Context, pgtype.UUID, []string) (map[string]TarefaDoMapa, error) {
			return map[string]TarefaDoMapa{}, nil
		},
		FontesDasTarefas: func(context.Context, sessao.Identidade, []string) (map[string][]FonteAcervo, error) {
			return map[string][]FonteAcervo{"t001": {{Nome: "pasta.md"}}}, nil
		},
	}
}

func (a *ambienteConsulta) admin() sessao.Identidade {
	return sessao.Identidade{TenantID: a.tenant, Papel: sessao.Admin}
}

func (a *ambienteConsulta) equipe() sessao.Identidade {
	return sessao.Identidade{TenantID: a.tenant, Papel: sessao.Atendente, Areas: []string{"juridico"}}
}

// visiveisAEquipe é o oráculo da permissão: perfis 0, 1 e 9.
func (a *ambienteConsulta) visiveisAEquipe() []linhaConsulta {
	var v []linhaConsulta
	for _, l := range a.linhas {
		if p := l.item.Linha % 10; p == 0 || p == 1 || p == 9 {
			v = append(v, l)
		}
	}
	return v
}
