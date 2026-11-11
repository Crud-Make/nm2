package agente

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// novoAmbienteAtendimentos serve só as rotas da aba Atendimentos, com as sessões de sempre.
func novoAmbienteAtendimentos(t *testing.T) ambiente {
	t.Helper()
	a := novoAmbiente(t)
	v := sessoesFalsas{
		"atend-a": {TenantID: a.tenantA, UsuarioID: novoUsuario(t, a.pool, a.tenantA, "Atendente A"), Papel: sessao.Atendente},
		"admin-b": {TenantID: a.tenantB, UsuarioID: novoUsuario(t, a.pool, a.tenantB, "Admin B"), Papel: sessao.Admin},
	}
	a.h = servidor.New(nil, "dev", a.m.rotasAtendimentos(v)...)
	return a
}

// novaConversa cria o contato e a conversa com a primeira entrada no horário dado.
func (a ambiente) novaConversa(t *testing.T, tenant pgtype.UUID, nome, texto string, em time.Time) (conv, msg pgtype.UUID) {
	t.Helper()
	err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error {
		c, err := contato.Garantir(t.Context(), tx, contato.Dados{TenantID: tenant, Canal: "whatsapp", IDExterno: aleatorio(t), Nome: nome})
		if err != nil {
			return err
		}
		r, err := conversa.RegistrarRecebida(t.Context(), tx, conversa.Mensagem{TenantID: tenant, ContatoID: c, Canal: "whatsapp",
			IDExterno: "wamid." + aleatorio(t), Tipo: "text", Previa: texto, Conteudo: corpoTexto(texto), EnviadaEm: em})
		conv, msg = r.ConversaID, r.MensagemID
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return conv, msg
}

func corpoTexto(texto string) []byte {
	b, _ := json.Marshal(map[string]any{"type": "text", "text": map[string]string{"body": texto}})
	return b
}

// mensagem grava uma mensagem na conversa; autor vazio é a entrada do cliente.
func (a ambiente) mensagem(t *testing.T, tenant, conv pgtype.UUID, direcao, autor, texto string, em time.Time) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := a.pool.QueryRow(t.Context(), `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo,
		conteudo, status, enviada_em, autor) VALUES ($1, $2, 'whatsapp', $3, $4, 'text', $5, 'enviada', $6, NULLIF($7, ''))
		RETURNING id`, tenant, conv, "wamid."+aleatorio(t), direcao, corpoTexto(texto), em, autor).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// turnoGravado grava um turno como o motor grava; resultado vazio = em andamento.
func (a ambiente) turnoGravado(t *testing.T, tenant, conv, gatilho pgtype.UUID, resultado, motivo string, inicio time.Time, vetos ...string) pgtype.UUID {
	t.Helper()
	fim := pgtype.Timestamptz{Time: inicio.Add(time.Minute), Valid: resultado != ""}
	vs, _ := json.Marshal(naoNulo(vetos))
	var id pgtype.UUID
	err := a.pool.QueryRow(t.Context(), `INSERT INTO turnos_agente (tenant_id, conversa_id, mensagem_gatilho_id, resultado,
		motivo, vetos, ferramentas, iniciado_em, terminado_em) VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6, '["marcar_horario"]', $7, $8)
		RETURNING id`, tenant, conv, gatilho, resultado, motivo, vs, inicio, fim).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

type paginaJSON struct {
	Itens   []atendimentoJSON
	Proximo string
}

func (a ambiente) pagina(t *testing.T, cookie, consulta string) paginaJSON {
	t.Helper()
	resp := a.chamar(t, http.MethodGet, "/v1/atendimentos"+consulta, cookie, "")
	var p paginaJSON
	if resp.Code != http.StatusOK || json.Unmarshal(resp.Body.Bytes(), &p) != nil {
		t.Fatalf("lista %q = %d %s", consulta, resp.Code, resp.Body)
	}
	return p
}

// Cenários 2-4: o mais novo primeiro, 50 por página com cursor, filtros e "em andamento".
func TestListarAtendimentos(t *testing.T) {
	a := novoAmbienteAtendimentos(t)
	base := time.Now().Add(-time.Hour)
	conv, msg := a.novaConversa(t, a.tenantA, "Maria", "oi", base)
	for i := range porPagina - 1 {
		g := a.mensagem(t, a.tenantA, conv, "entrada", "", fmt.Sprint(i), base.Add(time.Duration(i)*time.Second))
		a.turnoGravado(t, a.tenantA, conv, g, resultadoRespondeu, "", base.Add(time.Duration(i)*time.Second))
	}
	passou := a.turnoGravado(t, a.tenantA, conv, msg, resultadoPassou, MotivoPediuPessoa, base.Add(-time.Minute))
	outra, gatilho := a.novaConversa(t, a.tenantA, "João", "olá", base.Add(time.Minute))
	andando := a.turnoGravado(t, a.tenantA, outra, gatilho, "", "", base.Add(2*time.Minute))
	p := a.pagina(t, "atend-a", "")
	if len(p.Itens) != porPagina || p.Proximo == "" || p.Itens[0].Resultado != ResultadoEmAndamento || p.Itens[0].ID != andando.String() {
		t.Fatalf("primeira página: %d itens, próximo %q, topo %+v", len(p.Itens), p.Proximo, p.Itens[0])
	}
	if p.Itens[0].TerminadoEm != nil || p.Itens[0].Contato != "João" || p.Itens[0].Versao != 0 {
		t.Errorf("em andamento = %+v", p.Itens[0])
	}
	resto := a.pagina(t, "atend-a", "?depois="+p.Proximo)
	if len(resto.Itens) != 1 || resto.Proximo != "" || resto.Itens[0].ID != passou.String() || resto.Itens[0].Motivo != MotivoPediuPessoa {
		t.Fatalf("segunda página = %+v", resto)
	}
	filtros := []struct{ cookie, consulta, quer string }{
		{"atend-a", "?resultado=passou", passou.String()},
		{"atend-a", "?conversa=" + outra.String(), andando.String()},
		{"admin-b", "", ""}, // o escritório B não vê os do A
	}
	for _, f := range filtros {
		if got := idsDa(a.pagina(t, f.cookie, f.consulta)); got != f.quer {
			t.Errorf("%s %q = %q, quero %q", f.cookie, f.consulta, got, f.quer)
		}
	}
}

func idsDa(p paginaJSON) string {
	ids := make([]string, 0, len(p.Itens))
	for _, i := range p.Itens {
		ids = append(ids, i.ID)
	}
	return strings.Join(ids, ",")
}

func TestListarAtendimentos_Invalidos(t *testing.T) {
	a := novoAmbienteAtendimentos(t)
	for _, consulta := range []string{"?depois=xx", "?depois=" + novoCursor(time.Now(), pgtype.UUID{})[:10], "?conversa=1", "?resultado=em_andamento"} {
		if resp := a.chamar(t, http.MethodGet, "/v1/atendimentos"+consulta, "atend-a", ""); resp.Code != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", consulta, resp.Code)
		}
	}
	if resp := a.chamar(t, http.MethodGet, "/v1/atendimentos/1", "atend-a", ""); resp.Code != http.StatusBadRequest {
		t.Errorf("id inválido = %d, quero 400", resp.Code)
	}
}

func TestAtendimentos_SemSessao401(t *testing.T) {
	a := novoAmbienteAtendimentos(t)
	for _, c := range []string{"/v1/atendimentos", "/v1/atendimentos/resumo", "/v1/atendimentos/" + aleatorioUUID(t)} {
		if resp := a.chamar(t, http.MethodGet, c, "", ""); resp.Code != http.StatusUnauthorized {
			t.Errorf("%s sem sessão = %d", c, resp.Code)
		}
	}
}

func aleatorioUUID(t *testing.T) string {
	t.Helper()
	var id pgtype.UUID
	if err := id.Scan("01890000-0000-7000-8000-" + aleatorio(t)[:12]); err != nil {
		t.Fatal(err)
	}
	return id.String()
}
