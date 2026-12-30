package orquestrador

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	tituloPrivado = "Separação do sócio Otávio"
	comum         = "O escritório fecha às 18h"
)

// memoriaPrivada é um escritório com uma tarefa em espaço privado e quem lê: true = vê o privado.
type memoriaPrivada struct {
	ambienteInterno
	e        equipeInterna
	leitores map[string]sessao.Identidade
}

var veOPrivado = map[string]bool{"admin": true, "gestor": true, "membro": true, "fora": false}

func novaMemoriaPrivada(t *testing.T, roteiro ...iateste.Passo) memoriaPrivada {
	t.Helper()
	a := novoInterno(t, roteiro...)
	s := memoriaPrivada{ambienteInterno: a, e: a.equipe(t), leitores: map[string]sessao.Identidade{}}
	for nome := range veOPrivado {
		q := quem(s.e.tenant, pgtype.UUID{})
		if nome == "admin" || nome == "gestor" {
			q.Papel = sessao.Papel(nome)
		}
		a.scan(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7()::text || '@t.br', 'P', $2, 'x')
			RETURNING id`, &q.UsuarioID, s.e.tenant, string(q.Papel))
		s.leitores[nome] = q
	}
	var espaco pgtype.UUID
	a.scan(t, `WITH e AS (INSERT INTO espacos (tenant_id, nome, privado, ordem) VALUES ($1, 'Sócios', true, 'x') RETURNING id),
		l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'L', 'a' FROM e RETURNING id, espaco_id),
		t AS (INSERT INTO tarefas (tenant_id, descricao, origem, lista_id) SELECT $1, v, 'pessoa', id FROM l,
			unnest(ARRAY[$2, 'Contrato', 'RH']) v RETURNING id)
		SELECT espaco_id FROM l`, &espaco, s.e.tenant, tituloPrivado)
	a.scan(t, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3) RETURNING espaco_id`,
		&espaco, s.e.tenant, espaco, s.leitores["membro"].UsuarioID)
	return s
}

// memoria monta as memórias na hora da chamada: o teste troca o modelo de a.n no meio.
func (a ambienteInterno) memoria() *Memorias {
	return NovasMemorias(a.n.pool, a.n.modelo, a.n.teto, a.n.pessoas)
}

// guardar grava a memória direto no banco, como o histórico; dono nulo = do escritório.
func (s memoriaPrivada) guardar(t *testing.T, dono pgtype.UUID, texto string) (id pgtype.UUID) {
	t.Helper()
	s.scan(t, `INSERT INTO caco_memorias (tenant_id, usuario_id, tipo, texto) VALUES ($1, $2, 'fato', $3) RETURNING id`, &id,
		s.e.tenant, dono, texto)
	return id
}

func (s memoriaPrivada) pedir(t *testing.T, h http.HandlerFunc, q sessao.Identidade, id pgtype.UUID, corpo string) (int, string) {
	t.Helper()
	r := httptest.NewRequestWithContext(sessao.ComIdentidade(t.Context(), q), http.MethodPatch, "/v1/caco/memorias/x", strings.NewReader(corpo))
	r.SetPathValue("id", id.String())
	w := httptest.NewRecorder()
	h(w, r)
	return w.Code, w.Body.String()
}

func (s memoriaPrivada) texto(t *testing.T, id pgtype.UUID) (texto string) {
	t.Helper()
	s.scan(t, `SELECT texto FROM caco_memorias WHERE id = $1 AND esquecida_em IS NULL`, &texto, id)
	return texto
}

// O histórico: a memória que cita a tarefa privada só aparece na tela e nas rotas por id para quem vê a tarefa.
func TestMemoriaPrivada_TelaERotasPorID(t *testing.T) {
	s := novaMemoriaPrivada(t)
	s.guardar(t, pgtype.UUID{}, comum)
	s.guardar(t, pgtype.UUID{}, "Contrato novo só com o financeiro")
	citada := s.guardar(t, pgtype.UUID{}, "Lembrar: SEPARACAO  do sócio-Otávio, até sexta")
	outro := s.equipe(t)
	s.leitores["outro escritório"] = sessao.Identidade{TenantID: outro.tenant, UsuarioID: outro.usuario, Papel: sessao.Admin}
	for nome, q := range s.leitores {
		_, corpo := s.pedir(t, s.memoria().listarMemoriasHTTP, q, citada, "")
		daCasa := q.TenantID == s.e.tenant
		if strings.Contains(corpo, "SEPARACAO") != veOPrivado[nome] || strings.Contains(corpo, comum) != daCasa ||
			strings.Contains(corpo, "Contrato novo") != daCasa {
			t.Errorf("%s: lista = %s", nome, corpo)
		}
		quer := map[bool][2]int{true: {http.StatusForbidden, http.StatusForbidden}, false: {http.StatusNotFound, http.StatusNotFound}}[veOPrivado[nome]]
		if nome == "admin" {
			quer = [2]int{http.StatusOK, http.StatusNoContent}
		}
		if st, corpo := s.pedir(t, s.memoria().editarMemoriaHTTP, q, citada, `{"tipo":"combinado"}`); st != quer[0] {
			t.Errorf("%s: editar = %d %s", nome, st, corpo)
		}
		if st, _ := s.pedir(t, s.memoria().esquecerMemoriaHTTP, q, citada, ""); st != quer[1] {
			t.Errorf("%s: esquecer = %d, quer %d", nome, st, quer[1])
		}
		s.scan(t, `UPDATE caco_memorias SET esquecida_em = NULL WHERE id = $1 RETURNING id`, &citada, citada)
	}
}

// O filtro vem antes do limite: a memória comum mais antiga ainda entra no contexto cheio de memórias escondidas.
func TestMemoriaPrivada_ContextoDoCaco(t *testing.T) {
	s := novaMemoriaPrivada(t, classificou("tarefas", 0.9), classificou("tarefas", 0.9))
	s.tarefas.resposta = equipe.Resposta{Texto: "ok"}
	s.guardar(t, pgtype.UUID{}, comum)
	s.guardar(t, s.e.usuario, "Pessoal: "+tituloPrivado) // de quem perdeu o acesso
	for i := range paginaDeMemoriasNoTeste {
		s.guardar(t, pgtype.UUID{}, fmt.Sprintf("%s, nota %d", tituloPrivado, i))
	}
	s.perguntar(t, s.e)
	ctxDe := s.tarefas.pedidos[0].Identidade
	if strings.Contains(ctxDe, tituloPrivado) || !strings.Contains(ctxDe, comum) {
		t.Fatalf("contexto de quem não vê = %s", ctxDe)
	}
	s.scan(t, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT tenant_id, id, $2 FROM espacos
		WHERE tenant_id = $1 AND privado RETURNING espaco_id`, new(pgtype.UUID), s.e.tenant, s.e.usuario)
	s.scan(t, `INSERT INTO chat_mensagens (tenant_id, conversa_id, autor_id, texto) VALUES ($1, $2, $3, 'e agora?') RETURNING id`,
		&s.e.mensagem, s.e.tenant, s.e.conversa, s.e.usuario)
	s.perguntar(t, s.e)
	if ctxDe = s.tarefas.pedidos[1].Identidade; !strings.Contains(ctxDe, tituloPrivado) {
		t.Fatalf("contexto do membro = %s", ctxDe)
	}
}

// paginaDeMemoriasNoTeste passa de uma página da leitura.
const paginaDeMemoriasNoTeste = 230

// promover põe quem conversa na direção: só dela o Caco guarda memória do escritório (spec 113, item 8).
func (s memoriaPrivada) promover(t *testing.T) {
	t.Helper()
	s.scan(t, `UPDATE usuarios SET papel = 'admin' WHERE id = $1 RETURNING id`, new(pgtype.UUID), s.e.usuario)
}

// memorizar roda o job da memória da fala que veio depois de uma resposta que usou as ferramentas dadas (nil = sem pedido, a voz).
func (s memoriaPrivada) memorizar(t *testing.T, ferramentas []string) {
	t.Helper()
	s.respostaDoCaco(t, s.e, append([]string{}, ferramentas...))
	fala := s.falar(t, false, 2, "guarda")
	s.pedidoCom(t, fala, []string{})
	resposta := s.falar(t, true, 4, "ok")
	if ferramentas == nil {
		s.scan(t, `DELETE FROM pedidos_agente_interno WHERE tenant_id = $1 RETURNING id`, new(pgtype.UUID), s.e.tenant)
	}
	err := s.memoria().Memorizar(t.Context(), eventos.Recebido{TenantID: s.e.tenant, Dados: eventos.Dados{"usuarioId": s.e.usuario.String(),
		"conversaId": s.e.conversa.String(), "respostaId": resposta.String(), "resultado": resultadoRespondeu}})
	if err != nil {
		t.Fatal(err)
	}
}

// pedidoCom grava o pedido já respondido da fala, com as ferramentas usadas nela.
func (s memoriaPrivada) pedidoCom(t *testing.T, fala pgtype.UUID, ferramentas []string) {
	t.Helper()
	s.scan(t, `INSERT INTO pedidos_agente_interno (tenant_id, usuario_id, conversa_id, mensagem_id, ferramentas, resultado)
		VALUES ($1, $2, $3, $4, $5, 'respondeu') RETURNING id`, new(pgtype.UUID), s.e.tenant, s.e.usuario, s.e.conversa, fala, ferramentas)
}

func lembrarNoEscritorio(texto string) string {
	return fmt.Sprintf(`{"operacoes":[{"acao":"lembrar","tipo":"fato","texto":%q,"escritorio":true}]}`, texto)
}

func TestMemoriaPrivada_LembrarNaoVaiParaOEscritorio(t *testing.T) {
	casos := []struct {
		nome, texto  string
		ferramentas  []string
		doEscritorio int
	}{
		{"comum", comum, []string{}, 1},
		{"comum com ferramenta que não lê tarefa", comum, []string{"ver_processo"}, 1},
		{"palavra comum que é título de uma palavra", "Todo contrato passa pelo financeiro", []string{}, 1},
		{"cita o título", "A separacao do socio OTAVIO vence sexta", []string{}, 0},
		{"título de uma palavra em texto de tarefa", "A tarefa Contrato vence sexta", []string{}, 0},
		{"leu tarefa", "O sócio sai em março", []string{"listar_tarefas_da_lista"}, 0},
		{"ferramenta nova", "O sócio sai em março", []string{"ferramenta_de_amanha"}, 0},
		{"voz, sem pedido", "O sócio sai em março", nil, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t, iateste.Texto(lembrarNoEscritorio(c.texto)))
			s.promover(t)
			s.memorizar(t, c.ferramentas)
			if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND usuario_id IS NULL AND texto = $2`, s.e.tenant, c.texto); n != c.doEscritorio {
				t.Errorf("do escritório = %d, quer %d", n, c.doEscritorio)
			}
			if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND usuario_id = $2 AND texto = $3`, s.e.tenant, s.e.usuario, c.texto); n != 1-c.doEscritorio {
				t.Errorf("pessoal = %d, quer %d", n, 1-c.doEscritorio)
			}
		})
	}
}

func TestMemoriaPrivada_AtualizarNaoInjetaNaDoEscritorio(t *testing.T) {
	for _, c := range []struct {
		texto       string
		ferramentas []string
		troca       bool
	}{
		{"Reunião às segundas, 9h", []string{}, true},
		{"Reunião sobre a " + tituloPrivado, []string{}, false},
		{"Reunião sobre a saída do sócio", []string{"ver_tarefa_clickup"}, false},
	} {
		s := novaMemoriaPrivada(t)
		s.promover(t)
		id := s.guardar(t, pgtype.UUID{}, "Reunião às segundas")
		s.n.modelo = iateste.Novo(iateste.Texto(fmt.Sprintf(`{"operacoes":[{"acao":"atualizar","id":%q,"tipo":"fato","texto":%q}]}`, id.String(), c.texto)))
		s.memorizar(t, c.ferramentas)
		if n := s.contar(t, `SELECT count(*) FROM caco_memorias a JOIN caco_memorias n ON n.id = a.substituida_por WHERE a.id = $1
			AND a.esquecida_em IS NOT NULL AND n.esquecida_em IS NULL AND n.usuario_id IS NULL AND n.texto = $2`, id, c.texto); (n == 1) != c.troca {
			t.Errorf("%q: substituídas no escritório = %d", c.texto, n)
		}
		if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND usuario_id = $2 AND texto = $3`, s.e.tenant, s.e.usuario, c.texto); (n == 0) != c.troca {
			t.Errorf("%q: pessoais = %d", c.texto, n)
		}
	}
}

func TestMemoriaPrivada_EditarADoEscritorio(t *testing.T) {
	s := novaMemoriaPrivada(t)
	id := s.guardar(t, pgtype.UUID{}, comum)
	minha := s.guardar(t, s.leitores["admin"].UsuarioID, comum)
	corpo := `{"texto":"Resolver ` + tituloPrivado + `"}`
	for nome, q := range s.leitores {
		quer := http.StatusForbidden
		if nome == "admin" {
			quer = http.StatusBadRequest
		}
		if st, r := s.pedir(t, s.memoria().editarMemoriaHTTP, q, id, corpo); st != quer {
			t.Errorf("%s: %d %s", nome, st, r)
		}
	}
	if got := s.texto(t, id); got != comum {
		t.Errorf("do escritório ficou %q", got)
	}
	if st, r := s.pedir(t, s.memoria().editarMemoriaHTTP, s.leitores["admin"], minha, corpo); st != http.StatusOK {
		t.Errorf("pessoal: %d %s", st, r)
	}
	if st, r := s.pedir(t, s.memoria().editarMemoriaHTTP, s.leitores["admin"], id, `{"texto":"Fecha às 19h"}`); st != http.StatusOK {
		t.Errorf("comum: %d %s", st, r)
	}
}
