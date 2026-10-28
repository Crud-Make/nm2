package agente

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func textos(ms []mensagemDoAtendimentoJSON) []string {
	ts := make([]string, 0, len(ms))
	for _, m := range ms {
		ts = append(ts, m.Texto)
	}
	return ts
}

// Cenários 5, 7 e 11: só a rajada até o gatilho e só o que a IA enviou no turno; outro escritório = 404.
func TestVerAtendimento(t *testing.T) {
	a := novoAmbienteAtendimentos(t)
	base := time.Now().Add(-time.Hour)
	conv, _ := a.novaConversa(t, a.tenantA, "Maria", "antiga", base)
	a.mensagem(t, a.tenantA, conv, "saida", "humano", "resposta da equipe", base.Add(time.Minute))
	a.mensagem(t, a.tenantA, conv, "entrada", "", "bom dia", base.Add(2*time.Minute))
	gatilho := a.mensagem(t, a.tenantA, conv, "entrada", "", "quero marcar", base.Add(3*time.Minute))
	a.mensagem(t, a.tenantA, conv, "saida", "ia", "posso às 10h", base.Add(3*time.Minute+30*time.Second))
	a.mensagem(t, a.tenantA, conv, "entrada", "", "depois do turno", base.Add(10*time.Minute))
	a.mensagem(t, a.tenantA, conv, "saida", "ia", "de outro turno", base.Add(11*time.Minute))
	id := a.turnoGravado(t, a.tenantA, conv, gatilho, resultadoRespondeu, "", base.Add(3*time.Minute+10*time.Second), VetoRepeticao)
	resp := a.chamar(t, http.MethodGet, "/v1/atendimentos/"+id.String(), "atend-a", "")
	var d atendimentoDetalheJSON
	if resp.Code != http.StatusOK || json.Unmarshal(resp.Body.Bytes(), &d) != nil {
		t.Fatalf("detalhe = %d %s", resp.Code, resp.Body)
	}
	if c := textos(d.MensagensDoCliente); len(c) != 2 || c[0] != "bom dia" || c[1] != "quero marcar" {
		t.Errorf("do cliente = %v, quero a rajada até o gatilho", c)
	}
	if g := textos(d.MensagensDoAgente); len(g) != 1 || g[0] != "posso às 10h" || d.MensagensDoAgente[0].Tipo != "texto" {
		t.Errorf("do agente = %+v, quero só a saída do turno", d.MensagensDoAgente)
	}
	if d.Contato != "Maria" || d.Versao != 0 || len(d.Vetos) != 1 || d.Vetos[0] != VetoRepeticao || len(d.Ferramentas) != 1 {
		t.Errorf("atendimento = %+v", d.atendimentoJSON)
	}
	if resp := a.chamar(t, http.MethodGet, "/v1/atendimentos/"+id.String(), "admin-b", ""); resp.Code != http.StatusNotFound {
		t.Errorf("escritório B abrindo atendimento do A = %d, quero 404", resp.Code)
	}
}

// Cenário 7 ao contrário: o turno novo traz o número da versão que leu ao abrir.
func TestVerAtendimento_ComVersao(t *testing.T) {
	a := novoAmbienteAtendimentos(t)
	err := pgx.BeginFunc(t.Context(), a.pool, func(tx pgx.Tx) error { return GarantirPapeis(t.Context(), tx, a.tenantA, nichoDeTeste) })
	if err != nil {
		t.Fatal(err)
	}
	conv, gatilho := a.novaConversa(t, a.tenantA, "Ana", "oi", time.Now().Add(-time.Minute))
	id := a.turnoGravado(t, a.tenantA, conv, gatilho, resultadoPassou, MotivoPediuPessoa, time.Now().Add(-30*time.Second))
	_, err = a.pool.Exec(t.Context(), `UPDATE turnos_agente t SET versao_id = v.id FROM versoes_agente v
		JOIN agentes ag ON ag.id = v.agente_id WHERE t.id = $1 AND ag.tenant_id = $2 AND ag.papel = 'atendimento'`, id, a.tenantA)
	if err != nil {
		t.Fatal(err)
	}
	p := a.pagina(t, "atend-a", "")
	if len(p.Itens) != 1 || p.Itens[0].Versao != 1 || p.Itens[0].Motivo != MotivoPediuPessoa {
		t.Errorf("lista = %+v, quero a versão 1 e o motivo", p.Itens)
	}
}

// Cenários 1 e 13: números de 30 dias do escritório, sem o que é mais antigo nem o do outro escritório.
func TestResumoAtendimentos(t *testing.T) {
	a := novoAmbienteAtendimentos(t)
	vazio := a.resumo(t, "atend-a")
	if vazio.Total != 0 || len(vazio.Vetos) != 0 || len(vazio.Ferramentas) != 0 || vazio.Dias != diasDoResumo {
		t.Fatalf("resumo vazio = %+v", vazio)
	}
	agora := time.Now().Add(-48 * time.Hour)
	a.m.consumo.agora = func() time.Time { return agora.Add(time.Hour) } // a janela de 30 dias conta deste relógio
	conv, g := a.novaConversa(t, a.tenantA, "Maria", "oi", agora)
	a.turnoGravado(t, a.tenantA, conv, g, resultadoRespondeu, "", agora, VetoRepeticao, VetoRepeticao, VetoPromessa)
	g2 := a.mensagem(t, a.tenantA, conv, "entrada", "", "e aí", agora.Add(time.Minute))
	a.turnoGravado(t, a.tenantA, conv, g2, resultadoPassou, MotivoPediuPessoa, agora.Add(time.Minute), VetoRepeticao)
	velha := a.mensagem(t, a.tenantA, conv, "entrada", "", "velha", agora.AddDate(0, 0, -30))
	a.turnoGravado(t, a.tenantA, conv, velha, resultadoFalhou, motivoFalhou, agora.AddDate(0, 0, -30)) // 30 dias e 1 h antes do relógio
	convB, gB := a.novaConversa(t, a.tenantB, "Outro", "oi", agora)
	a.turnoGravado(t, a.tenantB, convB, gB, resultadoFalhou, motivoFalhou, agora)
	_, err := a.pool.Exec(t.Context(), `UPDATE turnos_agente SET falhas_ferramentas = '["marcar_horario"]'
		WHERE tenant_id = $1 AND mensagem_gatilho_id = $2`, a.tenantA, g2)
	if err != nil {
		t.Fatal(err)
	}
	r := a.resumo(t, "atend-a")
	got := fmt.Sprint(r.Total, r.PorResultado, r.Vetos, r.Ferramentas)
	quer := "2 map[falhou:0 filtrado:0 passou:1 respondeu:1] [{repeticao 3} {promessa_juridica 1}] [{marcar_horario 2 1}]"
	if got != quer {
		t.Errorf("resumo = %s\nquero    %s", got, quer)
	}
}

type resumoJSON struct {
	Dias, Total  int
	PorResultado map[string]int
	Vetos        []struct {
		Codigo string
		Vezes  int
	}
	Ferramentas []struct {
		Nome          string
		Vezes, Falhas int
	}
}

func (a ambiente) resumo(t *testing.T, cookie string) resumoJSON {
	t.Helper()
	resp := a.chamar(t, http.MethodGet, "/v1/atendimentos/resumo", cookie, "")
	var r resumoJSON
	if resp.Code != http.StatusOK || json.Unmarshal(resp.Body.Bytes(), &r) != nil {
		t.Fatalf("resumo = %d %s", resp.Code, resp.Body)
	}
	return r
}
