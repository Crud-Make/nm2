package formulario

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Spec 055-F: o limite por IP no formulário, a automação disparada pelo envio, o link novo e a conferência ao salvar.

func TestFormularioLimitePorIPEAutomacao(t *testing.T) {
	c := novaCenaFormulario(t)
	if _, err := c.pool.Exec(t.Context(), `INSERT INTO regras_automacao (tenant_id, nome, gatilho, acoes, ativa, alvo_tipo)
		VALUES ($1, 'Avisar pedido', 'tarefa.criada', '[]', true, 'tarefa')`, c.a.tenant); err != nil {
		t.Fatal(err)
	}
	id, token := c.formularioPedido(t)
	c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/formularios/"+id+"/publicar", "")
	publico := "/v1/publico/formulario/" + token
	envio := `{"respostas": [{"perguntaId": "nome", "valor": "Pedido"}, {"perguntaId": "tipo", "valor": "Não"}]}`
	for i := range maxEnviosPorIP {
		if st, _, b := c.pedir(t, "", http.MethodPost, publico, envio); st != http.StatusCreated {
			t.Fatalf("envio %d = %d %s", i+1, st, b)
		}
	}
	if st, _, _ := c.pedir(t, "", http.MethodPost, publico, envio); st != http.StatusTooManyRequests {
		t.Fatalf("envio %d do mesmo IP = %d, quer 429", maxEnviosPorIP+1, st)
	}
	jobs := c.contar(t, `SELECT count(*) FROM river_job WHERE kind = 'automacao.disparar' AND args->>'tenantId' = $1
		AND args->'fato'->>'fonte' = 'formulario'`, c.a.tenant.String())
	if jobs != maxEnviosPorIP {
		t.Fatalf("a automação devia disparar uma vez por envio com fonte formulario: %d", jobs)
	}
}

func TestFormularioNovoTokenDerrubaOAntigo(t *testing.T) {
	c := novaCenaFormulario(t)
	id, antigo := c.formularioPedido(t)
	c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/formularios/"+id+"/publicar", "")
	st, f, _ := c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/formularios/"+id+"/novo-token", "")
	if st != http.StatusOK || f["token"] == antigo || f["publicado"] != true {
		t.Fatalf("novo token = %d %v", st, f)
	}
	if st, _, _ := c.pedir(t, "", http.MethodGet, "/v1/publico/formulario/"+antigo, ""); st != http.StatusNotFound {
		t.Fatalf("link antigo = %d, quer 404", st)
	}
	if st, _, _ := c.pedir(t, "", http.MethodGet, "/v1/publico/formulario/"+f["token"].(string), ""); st != http.StatusOK {
		t.Fatalf("link novo = %d", st)
	}
	if st, _, _ := c.pedir(t, "gestor", http.MethodDelete, "/v1/clicknm/formularios/"+id, ""); st != http.StatusNoContent {
		t.Fatalf("apagar = %d", st)
	}
	if st, _, _ := c.pedir(t, "", http.MethodGet, "/v1/publico/formulario/"+f["token"].(string), ""); st != http.StatusNotFound {
		t.Fatalf("apagado = %d, quer 404", st)
	}
}

func TestFormularioConfereAoSalvar(t *testing.T) {
	c := novaCenaFormulario(t)
	lista := "/v1/clicknm/listas/" + c.a.lista.String() + "/formularios"
	statusB := statusPorNome(t, c.pool, c.b, tarefa.NoEspaco, c.b.espaco)
	casos := []struct{ perguntas, config, detail string }{
		{`[{"id": "a", "tipo": "texto_longo", "titulo": "A", "obrigatoria": true, "destino": "nome"}]`, "", "perguntas[0].destino"},
		{`[{"id": "a", "tipo": "texto_curto", "titulo": "A", "obrigatoria": false, "destino": "nome"}]`, "", "perguntas[0].obrigatoria"},
		{`[{"id": "a", "tipo": "texto_curto", "titulo": "A", "obrigatoria": true, "destino": "nome"},
			{"id": "b", "tipo": "texto_curto", "titulo": "B", "obrigatoria": true, "destino": "nome"}]`, "", "perguntas[1].destino"},
		{`[{"id": "a", "tipo": "texto_curto", "titulo": "A", "obrigatoria": false, "mostrarSe": {"perguntaId": "b", "igual": "x"}},
			{"id": "b", "tipo": "escolha_unica", "titulo": "B", "obrigatoria": false, "opcoes": ["x"]}]`, "", "perguntas[0].mostrarSe"},
		{`[{"id": "a", "tipo": "escolha_unica", "titulo": "A", "obrigatoria": false, "opcoes": ["Talvez"], "destino": "campo:` + c.campoTipo.String() + `"}]`, "", "perguntas[0].destino"},
		{`[{"id": "a", "tipo": "numero", "titulo": "A", "obrigatoria": false, "destino": "campo:` + c.campoObrig.String() + `"}]`, "", "perguntas[0].destino"},
		{`[]`, `"responsavelIds": ["` + c.b.usuario.String() + `"]`, "config.responsavelIds[0]"},
		{`[]`, `"responsavelIds": [], "statusId": "` + statusB["Em andamento"] + `"`, "config.statusId"},
	}
	for _, k := range casos {
		cfg := ""
		if k.config != "" {
			cfg = `, "config": {` + k.config + `, "respostasNaDescricao": true, "textoBotao": "Ir", "mensagemFinal": "Ok", "permitirReenviar": false}`
		}
		corpo := fmt.Sprintf(`{"nome": "F", "perguntas": %s%s}`, k.perguntas, cfg)
		if st, p, _ := c.pedir(t, "gestor", http.MethodPost, lista, corpo); st != http.StatusUnprocessableEntity || p["detail"] != k.detail {
			t.Errorf("%s: %d %v, quer 422 com %s", k.detail, st, p, k.detail)
		}
	}
	if st, _, _ := c.pedir(t, "atendente", http.MethodPost, lista, `{"nome": "F"}`); st != http.StatusForbidden {
		t.Errorf("atendente criando = %d, quer 403", st)
	}
	if st, _, _ := c.pedir(t, "gestorB", http.MethodPost, lista, `{"nome": "F"}`); st != http.StatusNotFound {
		t.Errorf("gestor do B criando na lista do A = %d, quer 404", st)
	}
}

// QA da 055-F: o telefone "(11) 99999-0000" chega ao campo Telefone em E.164; texto curto não vai para E-mail nem URL;
// o envio apaga os envios do formulário com mais de 24 h.
func TestFormularioTelefoneCompativeisEExpurgo(t *testing.T) {
	c := novaCenaFormulario(t)
	lista := "/v1/clicknm/listas/" + c.a.lista.String() + "/formularios"
	tel := campoDoEspaco(t, c.pool, c.a, "Telefone", "telefone", `{}`, false)
	email := campoDoEspaco(t, c.pool, c.a, "E-mail", "email", `{}`, false)
	url := campoDoEspaco(t, c.pool, c.a, "Site", "url", `{}`, false)
	for _, campo := range []string{email.String(), url.String()} {
		corpo := `{"nome": "F", "perguntas": [{"id": "a", "tipo": "texto_curto", "titulo": "A", "obrigatoria": false, "destino": "campo:` + campo + `"}]}`
		if st, p, _ := c.pedir(t, "gestor", http.MethodPost, lista, corpo); st != http.StatusUnprocessableEntity || p["detail"] != "perguntas[0].destino" {
			t.Errorf("texto_curto para o campo %s = %d %v, quer 422", campo, st, p)
		}
	}
	corpo := `{"nome": "Contato", "perguntas": [
		{"id": "nome", "tipo": "texto_curto", "titulo": "Nome", "obrigatoria": true, "destino": "nome"},
		{"id": "mail", "tipo": "email", "titulo": "E-mail", "obrigatoria": false, "destino": "campo:` + email.String() + `"},
		{"id": "fone", "tipo": "telefone", "titulo": "Telefone", "obrigatoria": true, "destino": "campo:` + tel.String() + `"}]}`
	st, f, b := c.pedir(t, "gestor", http.MethodPost, lista, corpo)
	if st != http.StatusCreated {
		t.Fatalf("criar formulário com telefone = %d %s", st, b)
	}
	c.pedir(t, "gestor", http.MethodPost, "/v1/clicknm/formularios/"+f["id"].(string)+"/publicar", "")
	publico := "/v1/publico/formulario/" + f["token"].(string)
	var formID string
	if err := c.pool.QueryRow(t.Context(), `SELECT id::text FROM formularios WHERE tenant_id = $1 AND token = $2`, c.a.tenant, f["token"]).Scan(&formID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.pool.Exec(t.Context(), `INSERT INTO formularios_envios (tenant_id, formulario_id, ip_hash, criado_em)
		VALUES ($1, $2, $3, now() - interval '25 hours'), ($1, $2, $3, now() - interval '23 hours')`, c.a.tenant, formID, make([]byte, 32)); err != nil {
		t.Fatal(err)
	}
	ruim := `{"respostas": [{"perguntaId": "nome", "valor": "Ana"}, {"perguntaId": "fone", "valor": "9999-00000"}]}`
	if st, p, _ := c.pedir(t, "", http.MethodPost, publico, ruim); st != http.StatusUnprocessableEntity || p["detail"] != "fone" || p["title"] != tituloTelefoneInvalido {
		t.Fatalf("telefone sem DDD = %d %v, quer 422 na pergunta", st, p)
	}
	bom := `{"respostas": [{"perguntaId": "nome", "valor": "Ana"}, {"perguntaId": "mail", "valor": "ana@exemplo.com"}, {"perguntaId": "fone", "valor": "(11) 99999-0000"}]}`
	if st, _, b := c.pedir(t, "", http.MethodPost, publico, bom); st != http.StatusCreated {
		t.Fatalf("telefone com máscara = %d %s", st, b)
	}
	if n := c.contar(t, `SELECT count(*) FROM tarefas_campos_valores WHERE tenant_id = $1 AND campo_id = $2 AND valor #>> '{}' = '+5511999990000'`,
		c.a.tenant, tel); n != 1 {
		t.Fatalf("o telefone devia chegar em E.164 ao campo: %d", n)
	}
	if n := c.contar(t, `SELECT count(*) FROM formularios_envios WHERE tenant_id = $1 AND formulario_id = $2 AND criado_em < now() - interval '24 hours'`,
		c.a.tenant, formID); n != 0 {
		t.Fatalf("o envio de mais de 24 h devia sair: %d", n)
	}
	if n := c.contar(t, `SELECT count(*) FROM formularios_envios WHERE tenant_id = $1 AND formulario_id = $2`, c.a.tenant, formID); n != 2 {
		t.Fatalf("ficam o de 23 h e o novo: %d", n)
	}
}
