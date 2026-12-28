package producao

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// Spec 090 com banco e modelo falso: o Caco redige, grava com autor, categoria e origem; lista filtra; tenant isola.

func novoCacoProducao(t *testing.T, roteiro ...iateste.Passo) (escritorios, *iateste.Falso) {
	t.Helper()
	pool := testebanco.Pool(t)
	e := escritorios{pool: pool, tenant: map[string]pgtype.UUID{}}
	e.tenant["a"] = e.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório A') RETURNING id`)
	e.tenant["b"] = e.inserir(t, `INSERT INTO tenants (nome) VALUES ('Escritório B') RETURNING id`)
	e.tenant["a2"] = e.tenant["a"]
	s := sessoesFalsas{}
	for _, token := range []string{"a", "a2", "b"} {
		s[token] = sessao.Identidade{TenantID: e.tenant[token], UsuarioID: e.usuario(t, token, "Usuário "+token, "atendente"), Papel: sessao.Atendente}
	}
	modelo := iateste.Novo(roteiro...)
	nomes := usuario.New(pool).Nomes
	ij := &IAJuridica{
		Modelo: modelo, TemChave: func(context.Context) bool { return true },
		Teto:  Teto{Estourado: func(context.Context, pgtype.UUID) bool { return false }, Somar: func(context.Context, pgtype.UUID, float64) {}},
		Tarja: func() Tarjador { return minutas.NovaTarja() }, Banco: pool, Nomes: nomes,
	}
	e.h = servidor.New(pool, "teste", append(Rotas(s, pool, nomes), ij.Rotas(s)...)...)
	return e, modelo
}

func TestCaco_RedigeGravaComAutorCategoriaOrigem(t *testing.T) {
	e, modelo := novoCacoProducao(t, iateste.Texto("CONTRATO DE HONORÁRIOS\n\nCONTRATANTE: Maria Souza, CPF [CPF DO CLIENTE]."))
	cliente := e.inserir(t, `INSERT INTO clientes (tenant_id, nome, rg) VALUES ($1, 'Maria Souza', '12.345') RETURNING id`, e.tenant["a"])
	corpo := `{"categoria":"contrato","tipoDocumento":"Contrato de honorários","area":"Cível","pedido":"30% no êxito",` +
		`"clienteId":"` + cliente.String() + `","anexos":[{"nome":"proposta.pdf","texto":"Proposta: 30% no êxito."}]}`
	st, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir", corpo)
	if st != http.StatusCreated || d["origem"] != "caco" || d["categoria"] != "contrato" || d["tipo"] != "documento" ||
		d["status"] != "rascunho" || d["nome"] != "Contrato de honorários — Maria Souza" || d["area"] != "Cível" ||
		d["autor"].(map[string]any)["nome"] != "Usuário a" || !strings.HasPrefix(d["conteudo"].(string), "CONTRATO DE HONORÁRIOS") {
		t.Fatalf("redigir = %d %v", st, d)
	}
	ped := modelo.Pedidos()[0]
	if !strings.Contains(ped.Volatil, "<anexo>") || !strings.Contains(ped.Estavel, "[CONFERIR: tema]") ||
		strings.Contains(ped.Volatil, "Maria Souza") || !strings.Contains(ped.Volatil, "RG: ") {
		t.Errorf("prompt sem anexo, sem regra ou com o nome sem tarja: %q", ped.Volatil)
	}
}

// A mesma Idempotency-Key devolve o mesmo documento sem chamar o modelo de novo; abrir traz os campos da 090.
func TestCaco_RedigirRepetidoDevolveOMesmo(t *testing.T) {
	e, modelo := novoCacoProducao(t, iateste.Texto("PROCURAÇÃO AD JUDICIA"))
	corpo := `{"categoria":"documento","tipoDocumento":"Procuração","pedido":"ad judicia"}`
	chave := "0190a000-0000-7000-8000-0000000000cd"
	_, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir", corpo, "Idempotency-Key", chave)
	if _, de_novo := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir", corpo, "Idempotency-Key", chave); de_novo["id"] != d["id"] {
		t.Errorf("repetir a chave redigiu outro: %v", de_novo["id"])
	}
	if n := len(modelo.Pedidos()); n != 1 {
		t.Errorf("repetir a chave chamou o modelo de novo: %d chamadas", n)
	}
	st, aberto := e.pedir(t, "a2", http.MethodGet, "/v1/documentos-producao/"+d["id"].(string), "")
	if st != http.StatusOK || aberto["origem"] != "caco" || aberto["tipoDocumento"] != "Procuração" || aberto["autor"] == nil {
		t.Errorf("ver = %d %v", st, aberto)
	}
}

func TestCaco_ListaFiltraMeusECategoria(t *testing.T) {
	e, _ := novoCacoProducao(t, iateste.Texto("PROCURAÇÃO"), iateste.Texto("OFÍCIO"))
	e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir", `{"categoria":"documento","tipoDocumento":"Procuração","pedido":"ad judicia"}`)
	e.pedir(t, "a2", http.MethodPost, "/v1/documentos-producao/redigir", `{"categoria":"oficio","tipoDocumento":"Ofício","pedido":"ao INSS"}`)
	_, meus := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao?meus=true", "")
	if got := nomes(meus); len(got) != 1 || got[0] != "Procuração" {
		t.Errorf("meus = %v", got)
	}
	_, oficios := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao?categoria=oficio", "")
	if got := nomes(oficios); len(got) != 1 || got[0] != "Ofício" {
		t.Errorf("categoria oficio = %v", got)
	}
	_, todos := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao", "")
	if len(todos["itens"].([]any)) != 2 {
		t.Errorf("todos = %v", nomes(todos))
	}
	for _, q := range []string{"categoria=peca", "meus=sim"} {
		if st, _ := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao?"+q, ""); st != http.StatusBadRequest {
			t.Errorf("%s = %d, quero 400", q, st)
		}
	}
}

func TestCaco_IsolaTenantERecusaSemSessao(t *testing.T) {
	e, modelo := novoCacoProducao(t, iateste.Texto("PETIÇÃO"))
	clienteB := e.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente B') RETURNING id`, e.tenant["b"])
	if st, _ := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir",
		`{"categoria":"peticao","tipoDocumento":"Petição inicial","pedido":"x","clienteId":"`+clienteB.String()+`"}`); st != http.StatusNotFound {
		t.Errorf("cliente do B = %d, quero 404", st)
	}
	_, d := e.pedir(t, "b", http.MethodPost, "/v1/documentos-producao/redigir", `{"categoria":"peticao","tipoDocumento":"Petição inicial","pedido":"x"}`)
	url := "/v1/documentos-producao/" + d["id"].(string) + "/reescrever-trecho"
	if st, _ := e.pedir(t, "a", http.MethodPost, url, `{"trecho":"a","instrucao":"b"}`); st != http.StatusNotFound {
		t.Errorf("reescrever do B = %d, quero 404", st)
	}
	if n := len(modelo.Pedidos()); n != 1 {
		t.Errorf("chamadas ao modelo = %d; 404 não pode gastar", n)
	}
	if st, _ := e.pedir(t, "", http.MethodPost, "/v1/documentos-producao/redigir", `{}`); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	grande := `{"categoria":"peticao","tipoDocumento":"P","pedido":"x","anexos":[{"nome":"a","texto":"` + strings.Repeat("a", 60001) + `"}]}`
	if st, _ := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir", grande); st != http.StatusRequestEntityTooLarge {
		t.Errorf("anexos grandes = %d, quero 413", st)
	}
	if st, _ := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir", `{"categoria":"peticao","tipoDocumento":" ","pedido":"x"}`); st != http.StatusBadRequest {
		t.Errorf("tipo vazio = %d, quero 400", st)
	}
}

// A IA que para no limite de tamanho deixa a marca no fim do documento; o trecho pela metade não volta para a tela.
func TestCaco_TextoCortadoNaoPassaPorPronto(t *testing.T) {
	cortado := iateste.Passo{Resposta: ia.Resposta{Texto: "DOS FATOS: o autor pela met", Parada: "max_tokens"}}
	e, _ := novoCacoProducao(t, cortado, cortado)
	st, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir", `{"categoria":"peticao","tipoDocumento":"Petição inicial","pedido":"x"}`)
	conteudo, _ := d["conteudo"].(string)
	if st != http.StatusCreated || !strings.HasPrefix(conteudo, "DOS FATOS: o autor pela met\n\n[TEXTO INCOMPLETO: ") {
		t.Fatalf("redigir cortado = %d %q; quero o texto que veio e a marca no fim", st, conteudo)
	}
	if !(Documento{Conteudo: conteudo}).Incompleto() || (Documento{Conteudo: "DOS FATOS [CPF DO CLIENTE]"}).Incompleto() {
		t.Error("Incompleto não segue a marca")
	}
	st, r := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/"+d["id"].(string)+"/reescrever-trecho", `{"trecho":"velho","instrucao":"mais formal"}`)
	if st != http.StatusServiceUnavailable || r["texto"] != nil {
		t.Errorf("reescrever cortado = %d %v; quero 503 sem o trecho pela metade", st, r)
	}
}

func TestCaco_ReescreveSemGravar(t *testing.T) {
	e, _ := novoCacoProducao(t, iateste.Texto("DOC"), iateste.Texto("trecho novo"))
	_, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir", `{"categoria":"outro","tipoDocumento":"Parecer jurídico","pedido":"x"}`)
	st, r := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/"+d["id"].(string)+"/reescrever-trecho", `{"trecho":"velho","instrucao":"mais formal"}`)
	if st != http.StatusOK || r["texto"] != "trecho novo" {
		t.Fatalf("reescrever = %d %v", st, r)
	}
	if _, aberto := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao/"+d["id"].(string), ""); aberto["conteudo"] != "DOC" || aberto["versao"] != float64(1) {
		t.Errorf("reescrever gravou: %v", aberto)
	}
}

// Spec 093, parte D: o ajuste devolve o documento inteiro, o resumo e a versão sem gravar; outro tenant é 404 sem IA.
func TestCaco_AjustaSemGravarEIsolaTenant(t *testing.T) {
	e, modelo := novoCacoProducao(t, iateste.Texto("DOC"), iateste.Texto("RESUMO: Troquei o valor.\nDOC NOVO"))
	_, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao/redigir", `{"categoria":"outro","tipoDocumento":"Parecer jurídico","pedido":"x"}`)
	url := "/v1/documentos-producao/" + d["id"].(string) + "/ajustar"
	if st, _ := e.pedir(t, "b", http.MethodPost, url, `{"instrucao":"troque o valor"}`); st != http.StatusNotFound {
		t.Fatalf("outro tenant = %d, quero 404", st)
	}
	if st, _ := e.pedir(t, "a", http.MethodPost, url, `{"instrucao":"  "}`); st != http.StatusUnprocessableEntity {
		t.Fatalf("vazia = %d, quero 422", st)
	}
	if len(modelo.Pedidos()) != 1 {
		t.Fatal("404 ou 422 chamou a IA")
	}
	st, r := e.pedir(t, "a", http.MethodPost, url, `{"instrucao":"troque o valor"}`)
	if st != http.StatusOK || r["conteudo"] != "DOC NOVO" || r["resumo"] != "Troquei o valor." || r["versao"] != float64(1) {
		t.Fatalf("ajustar = %d %v", st, r)
	}
	if f, ok := r["fontes"].([]any); !ok || len(f) != 0 || !modelo.Pedidos()[1].PesquisaWeb {
		t.Fatalf("fontes %v", r["fontes"])
	}
	if _, aberto := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao/"+d["id"].(string), ""); aberto["conteudo"] != "DOC" {
		t.Errorf("ajustar gravou: %v", aberto)
	}
}
