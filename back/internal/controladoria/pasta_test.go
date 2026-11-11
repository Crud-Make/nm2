package controladoria

import (
	"net/http"
	"strings"
	"testing"
)

// Spec 031-B pelas rotas: ver, editar e ligar contatos à pasta.

func (c carteira) contato(t *testing.T, token, nome, canal string) string {
	t.Helper()
	return c.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, $2, uuidv7()::text, $3) RETURNING id`,
		c.tenant[token], canal, nome).String()
}

func TestPasta_401(t *testing.T) {
	c := novaCarteira(t)
	pasta := "/v1/clientes/00000000-0000-0000-0000-000000000000"
	for _, p := range [][2]string{{http.MethodGet, pasta}, {http.MethodPatch, pasta},
		{http.MethodPut, pasta + "/contatos/00000000-0000-0000-0000-000000000000"},
		{http.MethodDelete, pasta + "/contatos/00000000-0000-0000-0000-000000000000"}} {
		if st, _ := c.pedir(t, "", p[0], p[1], `{"nome":"X"}`); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", p[0], p[1], st)
		}
	}
}

// Cenários 15, 18, 19 e 23: a pasta com responsáveis e contatos; de outro escritório, arquivada ou inexistente, 404.
func TestPasta_VerComContatosEIsola(t *testing.T) {
	c := novaCarteira(t)
	adv := c.usuario(t, "a", "Dra. Beatriz").String()
	id := c.criar(t, "a", `{"nome":"Maria","area":"civel","cpfCnpj":"52998224725","advogadoId":"`+adv+`"}`)
	wa := c.contato(t, "a", "Maria WhatsApp", "whatsapp")
	if st, _ := c.pedir(t, "a", http.MethodPut, "/v1/clientes/"+id+"/contatos/"+wa, ""); st != http.StatusNoContent {
		t.Fatalf("ligar = %d", st)
	}
	st, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes/"+id, "")
	contatos, _ := p["contatos"].([]any)
	if st != http.StatusOK || p["urgencia"] != "normal" || p["status"] != "falta_documento" || p["cpfCnpj"] != "52998224725" ||
		p["advogado"].(map[string]any)["nome"] != "Dra. Beatriz" || len(contatos) != 1 ||
		contatos[0].(map[string]any)["canal"] != "whatsapp" || p["criadoEm"] == nil {
		t.Fatalf("ver = %d %v", st, p)
	}
	arquivada := c.criar(t, "a", `{"nome":"Velha","area":"civel"}`)
	c.pedir(t, "a", http.MethodDelete, "/v1/clientes/"+arquivada, "")
	for token, caminho := range map[string]string{"b": id, "a": arquivada} {
		if st, _ := c.pedir(t, token, http.MethodGet, "/v1/clientes/"+caminho, ""); st != http.StatusNotFound {
			t.Errorf("GET %s por %s = %d, quero 404", caminho, token, st)
		}
	}
	for _, caminho := range []string{"00000000-0000-0000-0000-000000000000", "nao-e-uuid"} {
		if st, _ := c.pedir(t, "a", http.MethodGet, "/v1/clientes/"+caminho, ""); st != http.StatusNotFound {
			t.Errorf("GET %s = %d, quero 404", caminho, st)
		}
	}
}

// Cenários 16, 17 e 46: só o enviado muda, null limpa, ausente fica.
func TestPasta_EditarNullEAusente(t *testing.T) {
	c := novaCarteira(t)
	adv := c.usuario(t, "a", "Dr. Caio").String()
	id := c.criar(t, "a", `{"nome":"Maria","area":"civel","telefone":"11999","email":"m@x.com","advogadoId":"`+adv+`"}`)
	st, p := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id,
		`{"status":"em_andamento","urgencia":"alta","telefone":null,"advogadoId":null,"titulo":"Aposentadoria","cpfCnpj":"11.222.333/0001-81","prazoEstimado":"2026-12-01"}`)
	if st != http.StatusOK {
		t.Fatalf("editar = %d %v", st, p)
	}
	conferirCampos(t, p, map[string]any{"status": "em_andamento", "urgencia": "alta", "telefone": nil, "advogado": nil,
		"email": "m@x.com", "nome": "Maria", "area": "civel", "titulo": "Aposentadoria", "cpfCnpj": "11222333000181",
		"prazoEstimado": "2026-12-01"})
	_, p = c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id, `{"nome":" Maria Souza ","cpfCnpj":null}`)
	conferirCampos(t, p, map[string]any{"nome": "Maria Souza", "cpfCnpj": nil, "titulo": "Aposentadoria"})
	if st, _ := c.pedir(t, "b", http.MethodPatch, "/v1/clientes/"+id, `{"nome":"Do B"}`); st != http.StatusNotFound {
		t.Errorf("editar a do outro = %d, quero 404", st)
	}
	if _, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes/"+id, ""); p["nome"] != "Maria Souza" {
		t.Errorf("o B mudou a pasta do A: %v", p)
	}
}

// Cenário 44: campo inválido é 422 com o título do campo; corpo fora do contrato é 400; grande, 413.
func TestPasta_EditarRecusa(t *testing.T) {
	c := novaCarteira(t)
	id := c.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	outro := c.usuario(t, "b", "Do B").String()
	for corpo, titulo := range map[string]string{
		`{"nome":"   "}`: tituloNomeVazio, `{"nome":null}`: tituloNomeVazio,
		`{"area":null}`: tituloAreaInvalida, `{"area":"tributario"}`: tituloAreaInvalida,
		`{"status":null}`: tituloStatusInvalido, `{"status":"x"}`: tituloStatusInvalido,
		`{"urgencia":null}`: tituloUrgenciaInvalida, `{"urgencia":"x"}`: tituloUrgenciaInvalida,
		`{"cpfCnpj":"529.982.247-26"}`: tituloDocInvalido, `{"nascimento":"02/05/1980"}`: tituloDataInvalida,
		`{"prazoEstimado":"amanhã"}`: tituloPrazoInvalido, `{"estagiarioId":"` + outro + `"}`: tituloResponsavel,
	} {
		if st, e := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id, corpo); st != http.StatusUnprocessableEntity || e["title"] != titulo {
			t.Errorf("%s = %d %v, quero 422 %q", corpo, st, e, titulo)
		}
	}
	for _, corpo := range []string{`{`, `{}`, `{"extra":1}`, `{"telefone":1}`, `{"advogadoId":"x"}`, `{"cep":"12345678901"}`} {
		if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id, corpo); st != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", corpo, st)
		}
	}
	grande := `{"descricao":"` + strings.Repeat("x", 5000) + `"}`
	if st, _ := c.pedir(t, "a", http.MethodPatch, "/v1/clientes/"+id, grande); st != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo grande = %d, quero 413", st)
	}
}

// Cenário 19: repetir não duplica; contato em outra pasta é 409; de outro escritório é 404; desligar uma vez só.
func TestPasta_LigarEDesligarContato(t *testing.T) {
	c := novaCarteira(t)
	id := c.criar(t, "a", `{"nome":"Maria","area":"civel"}`)
	outra := c.criar(t, "a", `{"nome":"João","area":"civel"}`)
	doB := c.criar(t, "b", `{"nome":"Do B","area":"civel"}`)
	wa, ig, contatoB := c.contato(t, "a", "Maria", "whatsapp"), c.contato(t, "a", "maria.ig", "instagram"), c.contato(t, "b", "B", "whatsapp")
	ligar := func(token, pasta, contato string) int {
		st, _ := c.pedir(t, token, http.MethodPut, "/v1/clientes/"+pasta+"/contatos/"+contato, "")
		return st
	}
	for i, st := range []int{ligar("a", id, wa), ligar("a", id, wa), ligar("a", id, ig)} {
		if st != http.StatusNoContent {
			t.Errorf("ligar #%d = %d, quero 204", i+1, st)
		}
	}
	if _, p := c.pedir(t, "a", http.MethodGet, "/v1/clientes/"+id, ""); len(p["contatos"].([]any)) != 2 {
		t.Errorf("contatos = %v, quero 2 sem duplicar", p["contatos"])
	}
	if st := ligar("a", outra, wa); st != http.StatusConflict {
		t.Errorf("contato em outra pasta = %d, quero 409", st)
	}
	for nome, st := range map[string]int{"pasta do B": ligar("a", doB, wa), "contato do B": ligar("a", id, contatoB),
		"B na pasta do A": ligar("b", id, contatoB)} {
		if st != http.StatusNotFound {
			t.Errorf("%s = %d, quero 404", nome, st)
		}
	}
	desligar := "/v1/clientes/" + id + "/contatos/" + wa
	if st, _ := c.pedir(t, "b", http.MethodDelete, desligar, ""); st != http.StatusNotFound {
		t.Errorf("B desligando do A = %d, quero 404", st)
	}
	for i, quero := range []int{http.StatusNoContent, http.StatusNotFound} {
		if st, _ := c.pedir(t, "a", http.MethodDelete, desligar, ""); st != quero {
			t.Errorf("desligar #%d = %d, quero %d", i+1, st, quero)
		}
	}
	if st := ligar("a", outra, wa); st != http.StatusNoContent {
		t.Errorf("ligar à outra depois de desligar = %d, quero 204", st)
	}
}

func conferirCampos(t *testing.T, p map[string]any, quero map[string]any) {
	t.Helper()
	for k, v := range quero {
		if p[k] != v {
			t.Errorf("%s = %v, quero %v", k, p[k], v)
		}
	}
}
