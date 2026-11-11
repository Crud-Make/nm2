package conversa

import (
	"net/http"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 018, cenários 13, 16 e 24 pela rota: passar ao humano e ver o resumo; 401, 404 entre escritórios, 409 e 413.

func TestPassar_RegrasDaRota(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	conversa := e.comIA(t, "5511970101")
	c := novaCaixaDeTeste(t, e, nil)
	c.logar("ana", e, e.atendente(t, "Ana"))
	c.logar("intruso", outro, outro.atendente(t, "Zé"))
	caminho := "/v1/conversas/" + conversa.String() + "/passar"
	escuta := escutarConversas(t, pool)

	if st, _ := c.pedirCom(t, "", http.MethodPost, caminho, `{"motivo":"caso novo"}`); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if st, _ := c.pedirCom(t, "intruso", http.MethodPost, caminho, `{"motivo":"caso novo"}`); st != http.StatusNotFound {
		t.Errorf("outro escritório = %d, quero 404", st)
	}
	if st, _ := c.pedirCom(t, "ana", http.MethodPost, caminho, `{"motivo":"  "}`); st != http.StatusBadRequest {
		t.Errorf("motivo vazio = %d, quero 400", st)
	}
	if st, _ := c.pedirCom(t, "ana", http.MethodPost, caminho, `{"motivo":"x","outro":1}`); st != http.StatusBadRequest {
		t.Errorf("campo fora do contrato = %d, quero 400", st)
	}
	grande := `{"motivo":"` + strings.Repeat("a", corpoMaxPassar) + `"}`
	if st, _ := c.pedirCom(t, "ana", http.MethodPost, caminho, grande); st != http.StatusRequestEntityTooLarge {
		t.Errorf("corpo grande = %d, quero 413", st)
	}
	if e.avisosAbertos(t, "conversa_aguardando", conversa) != 0 {
		t.Fatal("pedido recusado abriu aviso")
	}

	st, corpo := c.pedirCom(t, "ana", http.MethodPost, caminho, `{"motivo":"Caso novo com prazo"}`)
	if st != http.StatusOK || corpo["atendimento"] != "aguardando_humano" || corpo["motivo"] != "Caso novo com prazo" {
		t.Fatalf("passar = %d %v, quero 200 em aguardando_humano com o motivo", st, corpo)
	}
	if tipo := proximoAviso(t, escuta, conversa); tipo != AvisoConversaPassada {
		t.Errorf("aviso de tempo real = %s, quero %s", tipo, AvisoConversaPassada)
	}
	if n := e.avisosAbertos(t, "conversa_aguardando", conversa); n != 1 {
		t.Errorf("%d avisos na Central, quero 1", n)
	}
	if st, _ := c.pedirCom(t, "ana", http.MethodPost, caminho, `{"motivo":"de novo"}`); st != http.StatusConflict {
		t.Errorf("já passada = %d, quero 409", st)
	}
}

func TestVerResumo_RegrasDaRota(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	conversa := e.comIA(t, "5511970102")
	c := novaCaixaDeTeste(t, e, nil)
	c.logar("ana", e, e.atendente(t, "Ana"))
	c.logar("intruso", outro, outro.atendente(t, "Zé"))
	caminho := "/v1/conversas/" + conversa.String() + "/resumo"

	if st, _ := c.pedir(t, "", http.MethodGet, caminho); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
	if st, corpo := c.pedir(t, "ana", http.MethodGet, caminho); st != http.StatusOK || corpo["resumo"] != "" ||
		len(corpo["compromissos"].([]any)) != 0 || corpo["resumoEm"] != nil {
		t.Errorf("antes do primeiro turno = %d %v, quero vazio com compromissos []", st, corpo)
	}
	if err := GravarResumo(t.Context(), pool, e.tenant, conversa, "Quer revisar a pensão", []string{"mandar a certidão"}); err != nil {
		t.Fatal(err)
	}
	st, corpo := c.pedir(t, "ana", http.MethodGet, caminho)
	if st != http.StatusOK || corpo["resumo"] != "Quer revisar a pensão" || corpo["compromissos"].([]any)[0] != "mandar a certidão" || corpo["resumoEm"] == nil {
		t.Errorf("resumo = %d %v", st, corpo)
	}
	if st, corpo := c.pedir(t, "intruso", http.MethodGet, caminho); st != http.StatusNotFound || corpo["resumo"] != nil {
		t.Errorf("outro escritório = %d %v, quero 404 sem o resumo", st, corpo)
	}
}
