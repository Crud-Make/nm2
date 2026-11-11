package conversa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Cenários da spec 003 cobertos aqui pela rota: 2, 6, 9, 11, 12, 26 e 27, e o 401 sem sessão.

// sessoesFalsas: o token é a chave; o login de verdade é de outro módulo.
type sessoesFalsas map[string]sessao.Identidade

func (s sessoesFalsas) Validar(_ context.Context, hash []byte) (sessao.Identidade, error) {
	for token, id := range s {
		if string(sessao.HashToken(token)) == string(hash) {
			return id, nil
		}
	}
	return sessao.Identidade{}, sessao.ErrSemSessao
}

type caixaDeTeste struct {
	h      http.Handler
	sessao sessoesFalsas
}

func novaCaixaDeTeste(t *testing.T, e escritorio, nomes map[pgtype.UUID]string) caixaDeTeste {
	t.Helper()
	s := sessoesFalsas{}
	buscar := func(_ context.Context, _ pgtype.UUID, _ []pgtype.UUID) (map[pgtype.UUID]string, error) {
		return nomes, nil
	}
	midias, err := midia.New(e.pool, midia.Config{Dir: t.TempDir(), ChaveURL: []byte("chave-de-teste-com-32-bytes-ok!!"), URLPublica: "https://teste.invalid"})
	if err != nil {
		t.Fatal(err)
	}
	return caixaDeTeste{h: servidor.New(e.pool, "teste", New(e.pool, midias).RotasCaixa(s, buscar)...), sessao: s}
}

// pedir faz a requisição como o usuário do tenant; token vazio vai sem cookie.
func (c caixaDeTeste) pedir(t *testing.T, token, metodo, caminho string) (int, map[string]any) {
	t.Helper()
	return c.pedirCom(t, token, metodo, caminho, "")
}

// pedirCom é o pedir com corpo.
func (c caixaDeTeste) pedirCom(t *testing.T, token, metodo, caminho, corpoPedido string) (int, map[string]any) {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, caminho, strings.NewReader(corpoPedido))
	if token != "" {
		r.Header.Set("Cookie", sessao.NomeCookie+"="+token)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	var corpo map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &corpo) // corpo vazio fica nil
	return w.Code, corpo
}

func (c caixaDeTeste) logar(token string, e escritorio, usuario pgtype.UUID) {
	c.sessao[token] = sessao.Identidade{TenantID: e.tenant, UsuarioID: usuario, Papel: sessao.Atendente}
}

func TestRotasCaixa_AssumirEDevolver(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551190", "w1", base)
	conversa := e.todas(t, Filtro{})[0].ID
	e.passarAoHumano(t, conversa)
	ana, bia := e.atendente(t, "Ana"), e.atendente(t, "Bia")
	c := novaCaixaDeTeste(t, e, map[pgtype.UUID]string{ana: "Ana", bia: "Bia"})
	c.logar("ana", e, ana)
	c.logar("bia", e, bia)
	url := "/v1/conversas/" + conversa.String()

	if st, _ := c.pedir(t, "", http.MethodPost, url+"/assumir"); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	for range 2 { // repetir pelo mesmo atendente dá o mesmo resultado
		st, corpo := c.pedir(t, "ana", http.MethodPost, url+"/assumir")
		if st != http.StatusOK || corpo["atendimento"] != "humano" || corpo["assumidaPor"].(map[string]any)["nome"] != "Ana" {
			t.Fatalf("Ana assumir = %d %v, quero 200 humano com Ana", st, corpo)
		}
	}
	if st, corpo := c.pedir(t, "bia", http.MethodPost, url+"/assumir"); st != http.StatusConflict || !strings.Contains(corpo["title"].(string), "Ana") {
		t.Errorf("Bia assumir = %d %v, quero 409 com o nome da Ana", st, corpo)
	}
	if st, _ := c.pedir(t, "bia", http.MethodPost, url+"/devolver"); st != http.StatusConflict {
		t.Errorf("Bia devolver = %d, quero 409", st)
	}
	st, corpo := c.pedir(t, "ana", http.MethodPost, url+"/devolver")
	if st != http.StatusOK || corpo["atendimento"] != "ia" || corpo["assumidaPor"] != nil || corpo["motivo"] != nil {
		t.Errorf("Ana devolver = %d %v, quero 200 ia sem quem assumiu nem motivo", st, corpo)
	}
}

func TestRotasCaixa_OutroTenant404(t *testing.T) {
	pool := testebanco.Pool(t)
	a, b := novoEscritorio(t, pool), novoEscritorio(t, pool)
	a.receber(t, "whatsapp", "551190", "w-a", base)
	conversaA := a.todas(t, Filtro{})[0].ID
	c := novaCaixaDeTeste(t, b, nil)
	c.logar("b", b, b.atendente(t, "Bia"))
	url := "/v1/conversas/" + conversaA.String()
	for _, pedido := range [][2]string{
		{http.MethodGet, url}, {http.MethodGet, url + "/mensagens"},
		{http.MethodPost, url + "/assumir"}, {http.MethodPost, url + "/devolver"},
	} {
		if st, _ := c.pedir(t, "b", pedido[0], pedido[1]); st != http.StatusNotFound {
			t.Errorf("%s %s do outro tenant = %d, quero 404", pedido[0], pedido[1], st)
		}
	}
}

func TestRotasCaixa_ListaComFiltros(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551190", "w1", base)
	e.receber(t, "instagram", "ig1", "i1", base)
	c := novaCaixaDeTeste(t, e, nil)
	c.logar("ana", e, e.atendente(t, "Ana"))
	for _, ruim := range []string{"?canal=sms", "?aba=precisa", "?cursor=adulterado", "?limite=0", "?naoLidas=talvez"} {
		if st, _ := c.pedir(t, "ana", http.MethodGet, "/v1/conversas"+ruim); st != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", ruim, st)
		}
	}
	st, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas?canal=instagram&naoLidas=1")
	itens, _ := corpo["itens"].([]any)
	if st != http.StatusOK || len(itens) != 1 {
		t.Fatalf("filtro instagram = %d %v, quero 1 conversa", st, corpo)
	}
	if contato := itens[0].(map[string]any)["contato"].(map[string]any); contato["telefone"] != nil {
		t.Errorf("Instagram mostrou telefone: %v", contato)
	}
	if _, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas?aba=fila"); len(corpo["itens"].([]any)) != 0 {
		t.Errorf("Fila trouxe conversa que está com a IA: %v", corpo)
	}
}

func TestRotasCaixa_TipoEParadasValidam(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	c := novaCaixaDeTeste(t, e, nil)
	c.logar("ana", e, e.atendente(t, "Ana"))
	for _, rota := range []string{"/v1/conversas?parada=true", "/v1/conversas/contagem?tipo=lead"} {
		if st, _ := c.pedir(t, "", http.MethodGet, rota); st != http.StatusUnauthorized {
			t.Errorf("%s sem sessão = %d, quero 401", rota, st)
		}
	}
	for _, ruim := range []string{"?tipo=socio", "?parada=talvez", "/contagem?tipo=socio", "/contagem?parada=talvez"} {
		if st, _ := c.pedir(t, "ana", http.MethodGet, "/v1/conversas"+ruim); st != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", ruim, st)
		}
	}
}

func TestRotasCaixa_TipoEParadas(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.parada(t, "551170", "entrada", 30*time.Hour)
	e.parada(t, "551171", "entrada", time.Hour)
	c := novaCaixaDeTeste(t, e, nil)
	c.logar("ana", e, e.atendente(t, "Ana"))
	st, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas?parada=true&tipo=lead")
	itens, _ := corpo["itens"].([]any)
	if st != http.StatusOK || len(itens) != 1 {
		t.Fatalf("paradas de lead = %d %v, quero 1", st, corpo)
	}
	item := itens[0].(map[string]any)
	parada, _ := item["parada"].(map[string]any)
	if item["tipoContato"] != "lead" || parada["faixa"] != "em_risco" || parada["vez"] != "escritorio" ||
		parada["motivo"] != "silencio" || parada["desde"] == nil {
		t.Errorf("item = %v, quero lead em risco com a vez do escritório", item)
	}
	_, corpo = c.pedir(t, "ana", http.MethodGet, "/v1/conversas?tipo=lead")
	for _, i := range corpo["itens"].([]any) {
		if m := i.(map[string]any); m["contato"].(map[string]any)["telefone"] == "551171" {
			if _, tem := m["parada"]; tem {
				t.Errorf("conversa em dia trouxe parada: %v", m)
			}
		}
	}
	if _, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas/contagem?parada=true&tipo=cliente"); corpo["todas"] != 0.0 {
		t.Errorf("contagem de clientes parados = %v, quero 0", corpo)
	}
}

func TestParaJSON_NomePadraoETipoDesconhecido(t *testing.T) {
	c := Resumo{Canal: "instagram", ContatoIDExterno: "igsid"}.paraJSON(nil)
	if c.Contato.Nome != "Cliente do Instagram" || c.Contato.Telefone != "" {
		t.Errorf("contato do Instagram sem nome = %+v", c.Contato)
	}
	m := Item{Tipo: "hologram", Direcao: "entrada", Status: "recebida"}.paraJSON(nil, nil)
	if m.Tipo != "nao_suportada" || m.Direcao != "recebida" {
		t.Errorf("mensagem de tipo desconhecido = %+v", m)
	}
	if texto := (Item{Tipo: "text", Conteudo: []byte(`{"text":{"body":"oi"}}`)}).paraJSON(nil, nil).Texto; texto != "oi" {
		t.Errorf("texto do WhatsApp = %q, quero oi", texto)
	}
}

// Critérios da spec 012 pela rota: 3, 6, 8, 9, 11, 12, 16 e 17, o 401, o 413 e a aba Minhas pela sessão.

func TestRotasEtiquetas_DefinirEListar(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	e.receber(t, "whatsapp", "551190", "w1", base)
	outro.receber(t, "whatsapp", "551191", "w-outro", base)
	conversa, doOutro := e.todas(t, Filtro{})[0].ID, outro.todas(t, Filtro{})[0].ID
	c := novaCaixaDeTeste(t, e, nil)
	c.logar("ana", e, e.atendente(t, "Ana"))
	c.logar("bia", outro, outro.atendente(t, "Bia"))
	url := "/v1/conversas/" + conversa.String() + "/etiquetas"

	if st, _ := c.pedirCom(t, "", http.MethodPut, url, `{"etiquetas":["x"]}`); st != http.StatusUnauthorized {
		t.Errorf("PUT sem sessão = %d, quero 401", st)
	}
	if st, _ := c.pedir(t, "", http.MethodGet, "/v1/etiquetas"); st != http.StatusUnauthorized {
		t.Errorf("GET /v1/etiquetas sem sessão = %d, quero 401", st)
	}
	for range 2 { // repetir dá o mesmo resultado
		st, corpo := c.pedirCom(t, "ana", http.MethodPut, url, `{"etiquetas":[" Urgente ","urgente","Cível"]}`)
		if st != http.StatusOK || fmt.Sprint(corpo["etiquetas"]) != "[Urgente Cível]" {
			t.Fatalf("PUT = %d %v, quero 200 [Urgente Cível]", st, corpo)
		}
	}
	vinteUma := `{"etiquetas":["` + strings.Repeat(`e","`, 20) + `e"]}`
	for _, ruim := range []string{`{"etiquetas":[""]}`, `{}`, `nao e json`, vinteUma, `{"etiquetas":["` + strings.Repeat("x", 41) + `"]}`} {
		if st, _ := c.pedirCom(t, "ana", http.MethodPut, url, ruim); st != http.StatusBadRequest {
			t.Errorf("PUT %.40s = %d, quero 400", ruim, st)
		}
	}
	grande := `{"etiquetas":["` + strings.Repeat("x", corpoMaxEtiquetas) + `"]}`
	if st, _ := c.pedirCom(t, "ana", http.MethodPut, url, grande); st != http.StatusRequestEntityTooLarge {
		t.Errorf("PUT grande = %d, quero 413", st)
	}
	for _, alheia := range []string{"/v1/conversas/" + doOutro.String() + "/etiquetas", "/v1/conversas/nao-e-uuid/etiquetas"} {
		if st, _ := c.pedirCom(t, "ana", http.MethodPut, alheia, `{"etiquetas":["invasao"]}`); st != http.StatusNotFound {
			t.Errorf("PUT %s = %d, quero 404", alheia, st)
		}
	}
	if _, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas"); fmt.Sprint(corpo["itens"].([]any)[0].(map[string]any)["etiquetas"]) != "[Urgente Cível]" {
		t.Errorf("lista = %v, quero a conversa com as etiquetas", corpo)
	}
	if st, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/etiquetas"); st != http.StatusOK || fmt.Sprint(corpo["itens"]) != "[Cível Urgente]" {
		t.Errorf("em uso = %d %v, quero 200 [Cível Urgente]", st, corpo)
	}
	if _, corpo := c.pedir(t, "bia", http.MethodGet, "/v1/etiquetas"); fmt.Sprint(corpo["itens"]) != "[]" {
		t.Errorf("outro escritório viu %v, quero []", corpo)
	}
}

func TestRotasCaixa_AbasEFiltrosDaURL(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551190", "w1", base)
	e.receber(t, "whatsapp", "551191", "w2", base.Add(time.Minute))
	ana, bia := e.atendente(t, "Ana"), e.atendente(t, "Bia")
	e.assumidaPor(t, e.todas(t, Filtro{})[0].ID, ana)
	c := novaCaixaDeTeste(t, e, map[pgtype.UUID]string{ana: "Ana"})
	c.logar("ana", e, ana)
	c.logar("bia", e, bia)
	vinteUma := strings.Repeat("&etiquetas=e", 21)
	for _, ruim := range []string{"?aba=precisa", "?modoEtiquetas=talvez", "?numero=ruim", "?" + vinteUma[1:]} {
		for _, rota := range []string{"/v1/conversas", "/v1/conversas/contagem"} {
			if ruim == "?aba=precisa" && rota == "/v1/conversas/contagem" {
				continue // a contagem não tem aba
			}
			if st, _ := c.pedir(t, "ana", http.MethodGet, rota+ruim); st != http.StatusBadRequest {
				t.Errorf("%s%s = %d, quero 400", rota, ruim, st)
			}
		}
	}
	// Critérios 16 e 17: os auxiliares vêm todos da URL e combinam com qualquer aba.
	if _, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas?aba=minhas&canal=instagram&naoLidas=1"); len(corpo["itens"].([]any)) != 0 {
		t.Errorf("Minhas no Instagram = %v, quero nenhuma", corpo)
	}
	for token, quero := range map[string]int{"ana": 1, "bia": 0} {
		if _, corpo := c.pedir(t, token, http.MethodGet, "/v1/conversas?aba=minhas"); len(corpo["itens"].([]any)) != quero {
			t.Errorf("Minhas de %s = %v, quero %d", token, corpo, quero)
		}
	}
	st, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas/contagem?etiquetas=a&etiquetas=b&modoEtiquetas=ou")
	if st != http.StatusOK || fmt.Sprint(corpo) != "map[automatico:0 fila:0 minhas:0 todas:0]" {
		t.Errorf("contagem com etiquetas = %d %v, quero tudo zero", st, corpo)
	}
	if _, corpo := c.pedir(t, "ana", http.MethodGet, "/v1/conversas/contagem"); fmt.Sprint(corpo) != "map[automatico:1 fila:0 minhas:1 todas:2]" {
		t.Errorf("contagem = %v, quero automático 1, minhas 1 e todas 2", corpo)
	}
}
