package agente

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
)

// Spec 021, cenários 1, 3, 8 e 11, pela rota: a equipe usa o mesmo caso de uso que a ferramenta.

const corpoConsulta = `{"titulo":"Remarcar a reunião","situacao":"O cliente quer sexta","falta":"Pode sexta às 10h?","tipo":"agendamento"}`

func ambienteDaConsulta(t *testing.T) ambiente {
	t.Helper()
	a := novoAmbiente(t)
	a.h = servidor.New(nil, "dev", a.m.RotasConsultaAgente(a.sessoes)...)
	return a
}

func lerConsulta(t *testing.T, corpo []byte) ConsultaJSON {
	t.Helper()
	var c ConsultaJSON
	if err := json.Unmarshal(corpo, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// avisoDaConsulta devolve o status do aviso consulta_equipe da conversa, ou "" sem aviso.
func avisoDaConsulta(t *testing.T, a ambiente, conv pgtype.UUID) string {
	t.Helper()
	var status string
	err := a.pool.QueryRow(t.Context(), `SELECT coalesce(max(status), '') FROM avisos WHERE tenant_id = $1
		AND tipo = 'consulta_equipe' AND ref_id = $2`, a.tenantA, conv).Scan(&status)
	if err != nil {
		t.Fatal(err)
	}
	return status
}

func TestConsultaHTTP_AbreUmaPorConversa(t *testing.T) {
	a := ambienteDaConsulta(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	resp := a.chamar(t, http.MethodPost, "/v1/conversas/"+conv.String()+"/consultas", "atend-a", corpoConsulta)
	if resp.Code != http.StatusCreated {
		t.Fatalf("abrir = %d %s", resp.Code, resp.Body)
	}
	c := lerConsulta(t, resp.Body.Bytes())
	if c.Status != ConsultaAguardandoEquipe || c.Origem != OrigemAgente || len(c.Eventos) != 1 ||
		c.Eventos[0].Quem != QuemEquipe || c.Eventos[0].UsuarioNome != "Atendente A" || c.Falas == nil {
		t.Errorf("consulta = %+v", c)
	}
	if s := avisoDaConsulta(t, a, conv); s != "aberto" {
		t.Errorf("aviso = %q, quero aberto", s)
	}
	if resp = a.chamar(t, http.MethodPost, "/v1/conversas/"+conv.String()+"/consultas", "admin-a", corpoConsulta); resp.Code != http.StatusConflict {
		t.Errorf("segunda = %d, quero 409", resp.Code)
	}
}

func TestConsultaHTTP_AtualizaEFecha(t *testing.T) {
	a := ambienteDaConsulta(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	c := lerConsulta(t, a.chamar(t, http.MethodPost, "/v1/conversas/"+conv.String()+"/consultas", "atend-a", corpoConsulta).Body.Bytes())
	atualizar, fechar := "/v1/consultas/"+c.ID+"/atualizar", "/v1/consultas/"+c.ID+"/fechar"
	resp := a.chamar(t, http.MethodPost, atualizar, "atend-a", `{"texto":"Sexta serve"}`)
	if resp.Code != http.StatusConflict {
		t.Errorf("atualizar esperando a equipe = %d, quero 409", resp.Code)
	}
	if _, err := a.pool.Exec(t.Context(), `UPDATE consultas SET status = 'aguardando_cliente' WHERE id = $1`, c.ID); err != nil {
		t.Fatal(err)
	}
	resp = a.chamar(t, http.MethodPost, atualizar, "atend-a", `{"texto":"Sexta serve"}`)
	if c = lerConsulta(t, resp.Body.Bytes()); resp.Code != http.StatusOK || c.Status != ConsultaAguardandoEquipe ||
		c.Eventos[len(c.Eventos)-1].Texto != "Sexta serve" {
		t.Errorf("atualizar = %d %+v", resp.Code, c)
	}
	resp = a.chamar(t, http.MethodPost, fechar, "atend-a", `{"motivo":"O cliente resolveu sozinho"}`)
	if c = lerConsulta(t, resp.Body.Bytes()); resp.Code != http.StatusOK || c.Status != ConsultaCancelada || c.FechadaEm == nil {
		t.Errorf("fechar = %d %+v", resp.Code, c)
	}
	if s := avisoDaConsulta(t, a, conv); s != "resolvido" {
		t.Errorf("aviso depois de fechar = %q, quero resolvido", s)
	}
	if resp = a.chamar(t, http.MethodPost, fechar, "atend-a", `{"motivo":"de novo"}`); resp.Code != http.StatusConflict {
		t.Errorf("fechar fechada = %d, quero 409", resp.Code)
	}
}

func TestConsultaHTTP_SegurancaETenant(t *testing.T) {
	a := ambienteDaConsulta(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	abrir := "/v1/conversas/" + conv.String() + "/consultas"
	if resp := a.chamar(t, http.MethodPost, abrir, "", corpoConsulta); resp.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", resp.Code)
	}
	if resp := a.chamar(t, http.MethodPost, abrir, "admin-b", corpoConsulta); resp.Code != http.StatusNotFound {
		t.Errorf("conversa de outro escritório = %d, quero 404", resp.Code)
	}
	if resp := a.chamar(t, http.MethodPost, abrir, "admin-a", `{"titulo":"x","situacao":"y","falta":"z","tipo":"urgente"}`); resp.Code != http.StatusBadRequest {
		t.Errorf("tipo inválido = %d, quero 400", resp.Code)
	}
	c := lerConsulta(t, a.chamar(t, http.MethodPost, abrir, "admin-a", corpoConsulta).Body.Bytes())
	if resp := a.chamar(t, http.MethodPost, "/v1/consultas/"+c.ID+"/fechar", "admin-b", `{"motivo":"x"}`); resp.Code != http.StatusNotFound {
		t.Errorf("fechar de outro escritório = %d, quero 404", resp.Code)
	}
	if resp := a.chamar(t, http.MethodPost, "/v1/consultas/"+c.ID+"/atualizar", "admin-b", `{"texto":"x"}`); resp.Code != http.StatusNotFound {
		t.Errorf("atualizar de outro escritório = %d, quero 404", resp.Code)
	}
}
