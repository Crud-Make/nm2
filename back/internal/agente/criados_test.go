package agente

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/nicho/advocacia"
)

func corpoCadastro(nome string) string {
	return fmt.Sprintf(`{"nome":%q,"assunto":"Rescisão e verbas trabalhistas","exemplos":["fui demitido","não recebi o FGTS","quero saber da rescisão"]}`, nome)
}

// criar cria pela rota e devolve o agente da resposta.
func (a ambiente) criar(t *testing.T, cookie, nome string) agenteJSON {
	t.Helper()
	resp := a.chamar(t, http.MethodPost, "/v1/agentes", cookie, corpoCadastro(nome))
	if resp.Code != http.StatusCreated {
		t.Fatalf("criar %q = %d %s", nome, resp.Code, resp.Body)
	}
	return decodificar(t, resp.Body.Bytes())
}

func decodificar(t *testing.T, b []byte) agenteJSON {
	t.Helper()
	var j agenteJSON
	if err := json.Unmarshal(b, &j); err != nil {
		t.Fatal(err)
	}
	return j
}

func caminho(j agenteJSON, sufixo string) string { return "/v1/agentes/" + j.ID.String() + sufixo }

// Cenário 1: nasce desligado, com a versão 1 publicada das instruções do nicho e as palavras do nicho.
func TestCriarAgente(t *testing.T) {
	a := novoAmbiente(t)
	j := a.criar(t, "admin-a", "  Trabalhista ")
	if j.Papel != PapelCriado || j.Ligado || j.Nome != "Trabalhista" || j.Publicada.Numero != 1 ||
		j.Publicada.Instrucoes != advocacia.AgenteCriado || len(j.Exemplos) != 3 || j.ID == nil {
		t.Fatalf("criado = %+v", j)
	}
	if len(j.PalavrasDoNicho) == 0 || j.Numeros == nil || !*j.Numeros.Todos || !*j.Numeros.Instagram {
		t.Fatalf("palavras do nicho e números padrão = %+v %+v", j.PalavrasDoNicho, j.Numeros)
	}
	// Listar: sistema primeiro, depois o criado; o atendente vê.
	resp := a.chamar(t, http.MethodGet, "/v1/agentes", "atend-a", "")
	var corpo struct{ Itens []agenteJSON }
	if err := json.Unmarshal(resp.Body.Bytes(), &corpo); err != nil || len(corpo.Itens) != 5 || corpo.Itens[4].Nome != "Trabalhista" {
		t.Fatalf("listar = %v %s", err, resp.Body)
	}
}

// Cenário 1: só admin cria; cadastro fora da régua do contrato é 400.
func TestCriarAgentePermissaoERegua(t *testing.T) {
	a := novoAmbiente(t)
	if r := a.chamar(t, http.MethodPost, "/v1/agentes", "atend-a", corpoCadastro("Trabalhista")); r.Code != http.StatusForbidden {
		t.Fatalf("atendente criando = %d, quero 403", r.Code)
	}
	if r := a.chamar(t, http.MethodPost, "/v1/agentes", "", corpoCadastro("Trabalhista")); r.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d, quero 401", r.Code)
	}
	for _, corpo := range []string{
		`{"nome":"","assunto":"a","exemplos":["a","b","c"]}`,
		`{"nome":"x","assunto":"a","exemplos":["a","b"]}`,
		`{"nome":"x","assunto":"a","exemplos":["a","b","c"],"extra":1}`,
	} {
		if r := a.chamar(t, http.MethodPost, "/v1/agentes", "admin-a", corpo); r.Code != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", corpo, r.Code)
		}
	}
}

// Cenários 1 e 8: nome único sem diferença de maiúscula entre os ativos; até 20 ativos; arquivar libera os dois.
func TestNomeUnicoELimite(t *testing.T) {
	a := novoAmbiente(t)
	primeiro := a.criar(t, "admin-a", "Agente 0")
	if r := a.chamar(t, http.MethodPost, "/v1/agentes", "admin-a", corpoCadastro("agente 0")); r.Code != http.StatusConflict {
		t.Fatalf("nome repetido = %d, quero 409", r.Code)
	}
	a.criar(t, "admin-b", "Agente 0") // outro escritório pode
	for i := 1; i < maxCriados; i++ {
		a.criar(t, "admin-a", fmt.Sprintf("Agente %d", i))
	}
	if r := a.chamar(t, http.MethodPost, "/v1/agentes", "admin-a", corpoCadastro("Agente 21")); r.Code != http.StatusConflict {
		t.Fatalf("21º = %d, quero 409", r.Code)
	}
	if r := a.chamar(t, http.MethodPost, caminho(primeiro, "/duplicar"), "admin-a", ""); r.Code != http.StatusConflict {
		t.Fatalf("duplicar no limite = %d, quero 409", r.Code)
	}
	if r := a.chamar(t, http.MethodPost, caminho(primeiro, "/arquivar"), "admin-a", ""); r.Code != http.StatusOK {
		t.Fatalf("arquivar = %d %s", r.Code, r.Body)
	}
	a.criar(t, "admin-a", "Agente 0") // a vaga e o nome voltam
}

// Cenários 1 e 5: editar o cadastro; duplicar copia publicada, palavras, números e material, desligado, "Cópia de".
func TestEditarEDuplicar(t *testing.T) {
	a := novoAmbiente(t)
	var copiou [2]pgtype.UUID
	a.m.copiarMaterial = func(_ context.Context, _ pgx.Tx, _, de, para pgtype.UUID) error {
		copiou = [2]pgtype.UUID{de, para}
		return nil
	}
	j := a.criar(t, "admin-a", "Trabalhista")
	a.criar(t, "admin-a", "Previdenciário")
	if r := a.chamar(t, http.MethodPut, caminho(j, "/cadastro"), "admin-a", corpoCadastro("previdenciário")); r.Code != http.StatusConflict {
		t.Fatalf("editar para nome em uso = %d, quero 409", r.Code)
	}
	r := a.chamar(t, http.MethodPut, caminho(j, "/cadastro"), "admin-a", corpoCadastro("Trabalhista e rescisão"))
	if r.Code != http.StatusOK || decodificar(t, r.Body.Bytes()).Nome != "Trabalhista e rescisão" {
		t.Fatalf("editar = %d %s", r.Code, r.Body)
	}
	rascunho := `{"instrucoes":"Atenda só causas trabalhistas.","palavras":["quero um humano"]}`
	if r := a.chamar(t, http.MethodPut, caminho(j, "/rascunho"), "admin-a", rascunho); r.Code != http.StatusOK {
		t.Fatalf("rascunho do criado = %d %s", r.Code, r.Body)
	}
	a.canais[a.tenantA] = true
	if r := a.chamar(t, http.MethodPost, caminho(j, "/publicar"), "admin-a", ""); r.Code != http.StatusOK {
		t.Fatalf("publicar do criado = %d %s", r.Code, r.Body)
	}
	if r := a.chamar(t, http.MethodPut, caminho(j, "/ligado"), "admin-a", `{"ligado":true}`); r.Code != http.StatusOK {
		t.Fatalf("ligar o criado = %d %s", r.Code, r.Body)
	}
	r = a.chamar(t, http.MethodPost, caminho(j, "/duplicar"), "admin-a", "")
	c := decodificar(t, r.Body.Bytes())
	if r.Code != http.StatusCreated || c.Nome != "Cópia de Trabalhista e rescisão" || c.Ligado || c.Publicada.Numero != 1 ||
		c.Publicada.Instrucoes != "Atenda só causas trabalhistas." || len(c.Publicada.Palavras) != 1 {
		t.Fatalf("duplicar = %d %+v", r.Code, c)
	}
	if copiou != [2]pgtype.UUID{*j.ID, *c.ID} {
		t.Fatalf("material copiado de %v para %v", copiou[0], copiou[1])
	}
	if got := nomeDaCopia(strings.Repeat("a", 60)); len([]rune(got)) != maxNomeAgente {
		t.Fatalf("cópia de nome longo com %d caracteres", len([]rune(got)))
	}
}
