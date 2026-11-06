package minutas

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 056-B1, assistente de perfil (item 12): de 3 a 10 peças prontas do próprio advogado, tarjadas; a proposta
// validada contra CamposPerfil volta sem gravar nada; IA fora ou fora do esquema → 503.

const propostaValida = "```json\n" + `{"tom": "técnico e direto", "formalidade": "formal", "extensao": "detalhada",
	"estrutura": "fatos, direito, pedidos", "usar": ["data venia"], "evitar": ["outrossim"]}` + "\n```"

func (e ambiente) pecasProntas(t *testing.T, n int) []pgtype.UUID {
	t.Helper()
	ids := make([]pgtype.UUID, 0, n)
	for i := range n {
		ids = append(ids, e.estiloDe(t, e.a, e.a.usuario, "pronto", "Peça "+string(rune('A'+i))+" do Dr. assinada por "+terceiroPerfil+"."))
	}
	return ids
}

func (e ambiente) propor(t *testing.T, ids []pgtype.UUID, quero int) (CamposPerfil, string) {
	t.Helper()
	textos := make([]string, 0, len(ids))
	for _, id := range ids {
		textos = append(textos, id.String())
	}
	corpo, _ := json.Marshal(map[string]any{"pecaIds": textos})
	resp := e.chamar(t, http.MethodPost, "/v1/perfis-escrita/assistente", "sessao-a", string(corpo))
	if resp.Code != quero {
		t.Fatalf("propor = %d %s, quero %d", resp.Code, resp.Body, quero)
	}
	var c CamposPerfil
	_ = json.Unmarshal(resp.Body.Bytes(), &c)
	return c, resp.Body.String()
}

func TestAssistentePropoeCamposSemGravar(t *testing.T) {
	e := novoAmbiente(t, iateste.Passo{Resposta: ia.Resposta{Texto: propostaValida, Uso: ia.Uso{Entrada: 900, Saida: 120, CustoCentavos: 0.3}}})
	c, _ := e.propor(t, e.pecasProntas(t, 3), http.StatusOK)
	if c.Tom != "técnico e direto" || c.Formalidade != "formal" || c.Extensao != "detalhada" || len(c.Usar) != 1 {
		t.Errorf("proposta = %+v", c)
	}
	p := e.falso.Pedidos()[0]
	if p.Modelo != ia.ModeloConversa || p.Esforco != ia.EsforcoMedio || p.MaxTokens != maxTokensAssistente {
		t.Errorf("pedido = modelo %s, esforço %s, teto %d", p.Modelo, p.Esforco, p.MaxTokens)
	}
	texto := p.Mensagens[0].Texto
	if strings.Contains(texto, terceiroPerfil) || !strings.Contains(texto, "Peça A") || !strings.Contains(texto, "Peça C") {
		t.Errorf("peças sem tarja ou faltando: %s", texto)
	}
	if n := e.contar(t, "SELECT count(*) FROM perfis_escrita WHERE tenant_id = $1", e.a.tenant); n != 0 {
		t.Errorf("o assistente gravou %d perfis", n)
	}
}

func TestAssistenteRecusaPecasForaDaRegra(t *testing.T) {
	e := novoAmbiente(t)
	colega := e.colega(t)
	tres := e.pecasProntas(t, 3)
	casos := map[string][]pgtype.UUID{
		"duas peças":      tres[:2],
		"onze peças":      append(e.pecasProntas(t, 8), tres...),
		"repetida":        {tres[0], tres[1], tres[1]},
		"ainda extraindo": {tres[0], tres[1], e.estiloDe(t, e.a, e.a.usuario, "extraindo", "")},
		"ilegível":        {tres[0], tres[1], e.estiloDe(t, e.a, e.a.usuario, "ilegivel", "")},
		"do colega":       {tres[0], tres[1], e.estiloDe(t, e.a, colega, "pronto", "do colega")},
		"de outro tenant": {tres[0], tres[1], e.estiloDe(t, e.b, e.b.usuario, "pronto", "do B")},
	}
	quem := Quem{TenantID: e.a.tenant, UsuarioID: e.a.usuario}
	for nome, ids := range casos {
		t.Run(nome, func(t *testing.T) {
			_, err := e.m.ProporPerfil(t.Context(), quem, ids)
			_, peca := errors.AsType[PecaInvalida](err)
			if !peca && !errors.Is(err, ErrPecasAssistente) {
				t.Errorf("erro = %v, quero peça inválida ou fora do limite", err)
			}
		})
	}
	// Pela rota (o limite é 5 por minuto): o 422 diz o motivo.
	if _, corpo := e.propor(t, casos["ainda extraindo"], http.StatusUnprocessableEntity); !strings.Contains(corpo, "ainda está sendo lida") {
		t.Errorf("422 sem o motivo: %s", corpo)
	}
	if n := len(e.falso.Pedidos()); n != 0 {
		t.Errorf("a IA foi chamada %d vezes com peças fora da regra", n)
	}
}

func TestAssistenteSemIAOuForaDoEsquema503(t *testing.T) {
	casos := map[string]iateste.Passo{
		"fora do ar":   iateste.Falha(ia.ErrIndisponivel),
		"sem chave":    iateste.Falha(ia.ErrChaveRecusada),
		"não é JSON":   iateste.Texto("O advogado escreve de forma técnica."),
		"enum fora":    iateste.Texto(`{"tom": "x", "formalidade": "barroca", "extensao": "media"}`),
		"sem tom":      iateste.Texto(`{"formalidade": "formal", "extensao": "media"}`),
	}
	for nome, passo := range casos {
		t.Run(nome, func(t *testing.T) {
			e := novoAmbiente(t, passo)
			_, corpo := e.propor(t, e.pecasProntas(t, 3), http.StatusServiceUnavailable)
			if !strings.Contains(corpo, "detail") {
				t.Errorf("503 sem o motivo: %s", corpo)
			}
		})
	}
}

// A IA que manda campo a mais, expressão vazia, longa ou lista longa não derruba a proposta: o extra sai, a vazia
// some, a longa é cortada em 120 e a lista em 30.
func TestAssistenteAparaAPropostaDaIA(t *testing.T) {
	longa := strings.Repeat("é", 130)
	muitas := `"x"` + strings.Repeat(`, "x"`, 34)
	e := novoAmbiente(t, iateste.Texto(`{"tom": "seco", "formalidade": "simples", "extensao": "concisa", "nota": 10,
		"usar": ["  ", "`+longa+`", "data venia"], "evitar": [`+muitas+`]}`))
	c, corpo := e.propor(t, e.pecasProntas(t, 3), http.StatusOK)
	if len(c.Usar) != 2 || c.Usar[0] != strings.Repeat("é", maxExpressao) || c.Usar[1] != "data venia" || len(c.Evitar) != maxExpressoes {
		t.Errorf("proposta aparada = %s", corpo)
	}
	if strings.Contains(corpo, "nota") {
		t.Errorf("campo a mais voltou: %s", corpo)
	}
}

// Dado pessoal que a tarja não pega (CPF com dígito errado) numa peça barra o assistente com 422, sem chamar a IA.
func TestAssistenteComDadoPessoalSobrando422(t *testing.T) {
	e := novoAmbiente(t)
	ids := append(e.pecasProntas(t, 2), e.estiloDe(t, e.a, e.a.usuario, "pronto", "CPF 123.456.789-00 do réu."))
	if _, corpo := e.propor(t, ids, http.StatusUnprocessableEntity); !strings.Contains(corpo, "sobrou dado pessoal") {
		t.Errorf("422 sem o motivo: %s", corpo)
	}
	if n := len(e.falso.Pedidos()); n != 0 {
		t.Errorf("a IA foi chamada %d vezes com dado pessoal", n)
	}
}
