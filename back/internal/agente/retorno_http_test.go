package agente

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// Spec 028, cenários 1 a 3 e 12, pela rota: a equipe usa o mesmo caso de uso que a ferramenta.

func ambienteDoRetorno(t *testing.T) ambiente {
	t.Helper()
	a := novoAmbiente(t)
	fila, err := river.NewClient(riverpgxv5.New(a.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	agora := time.Date(2026, 10, 29, 13, 0, 0, 0, time.UTC)
	a.m.agora = func() time.Time { return agora }
	a.h = servidor.New(nil, "dev", a.m.RotasRetorno(a.sessoes, fila)...)
	return a
}

func conversaDoRetorno(t *testing.T, pool *pgxpool.Pool, tenant pgtype.UUID) pgtype.UUID {
	t.Helper()
	var conv pgtype.UUID
	err := pool.QueryRow(t.Context(), `WITH c AS (INSERT INTO contatos (tenant_id, canal, id_externo)
		VALUES ($1, 'whatsapp', uuidv7()::text) RETURNING id)
		INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em) SELECT $1, id, 'whatsapp', now() FROM c
		RETURNING id`, tenant).Scan(&conv)
	if err != nil {
		t.Fatal(err)
	}
	return conv
}

func corpoRetorno(quando time.Time) string {
	return fmt.Sprintf(`{"motivo":"Conferir o depósito","paraQuando":%q,"prometido":"Te chamo segunda para ver se o valor caiu"}`,
		quando.Format(time.RFC3339))
}

func lerProblema(t *testing.T, corpo []byte) (titulo, detalhe string) {
	t.Helper()
	var p struct{ Title, Detail string }
	if err := json.Unmarshal(corpo, &p); err != nil {
		t.Fatal(err)
	}
	return p.Title, p.Detail
}

func TestRetornoHTTP_AgendaUmPorConversaECancela(t *testing.T) {
	a := ambienteDoRetorno(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	rota := "/v1/conversas/" + conv.String() + "/retorno"
	segunda := a.m.agora().Add(4 * 24 * time.Hour)
	resp := a.chamar(t, http.MethodPost, rota, "atend-a", corpoRetorno(segunda))
	if resp.Code != http.StatusCreated {
		t.Fatalf("agendar = %d %s", resp.Code, resp.Body)
	}
	var r retornoJSON
	if err := json.Unmarshal(resp.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.AgendadoPor != "Atendente A" || !r.ParaQuando.Equal(segunda) {
		t.Errorf("retorno = %+v", r)
	}
	var jobs int
	err := a.pool.QueryRow(t.Context(), `SELECT count(*) FROM river_job WHERE kind = 'agente.retorno'
		AND args->>'retorno_id' = $1 AND scheduled_at = $2`, r.ID, segunda).Scan(&jobs)
	if err != nil || jobs != 1 {
		t.Fatalf("jobs do disparo = %d (%v), quero 1 na hora do retorno", jobs, err)
	}
	resp = a.chamar(t, http.MethodPost, rota, "admin-a", corpoRetorno(segunda.Add(time.Hour)))
	if _, detalhe := lerProblema(t, resp.Body.Bytes()); resp.Code != http.StatusConflict || !strings.Contains(detalhe, "02/11/2026 10:00") {
		t.Errorf("segundo = %d %q, quero 409 com a data do vivo", resp.Code, detalhe)
	}
	resp = a.chamar(t, http.MethodPost, rota+"/cancelar", "admin-a", `{"motivo":"Cliente já mandou o comprovante"}`)
	if resp.Code != http.StatusOK || !strings.Contains(resp.Body.String(), `"motivoCancelamento":"Cliente já mandou o comprovante"`) {
		t.Fatalf("cancelar = %d %s", resp.Code, resp.Body)
	}
	if resp = a.chamar(t, http.MethodGet, rota, "atend-a", ""); resp.Code != http.StatusNoContent {
		t.Errorf("ver depois de cancelar = %d, quero 204", resp.Code)
	}
	var por pgtype.UUID
	if err := a.pool.QueryRow(t.Context(), `SELECT cancelado_por_usuario FROM retornos WHERE id = $1`, r.ID).Scan(&por); err != nil || !por.Valid {
		t.Errorf("cancelado por = %v (%v), quero quem cancelou", por, err)
	}
	conferirEventosDoRetorno(t, a)
}

// conferirEventosDoRetorno: um agendado e um cancelado no barramento do A (o 409 não publica), nada no B.
func conferirEventosDoRetorno(t *testing.T, a ambiente) {
	t.Helper()
	for _, nome := range []string{EventoRetornoAgendado, EventoRetornoCancelado} {
		if n := testebanco.Eventos(t, a.pool, a.tenantA, nome); n != 1 {
			t.Errorf("%s no barramento = %d, quero 1", nome, n)
		}
		if n := testebanco.Eventos(t, a.pool, a.tenantB, nome); n != 0 {
			t.Errorf("%s vazou para outro tenant: %d", nome, n)
		}
	}
}

// Cenário 2: a recusa ensina agora e a faixa válida.
func TestRetornoHTTP_DataForaDaFaixa(t *testing.T) {
	a := ambienteDoRetorno(t)
	rota := "/v1/conversas/" + conversaDoRetorno(t, a.pool, a.tenantA).String() + "/retorno"
	for nome, quando := range map[string]time.Time{
		"passado": a.m.agora().Add(-time.Hour), "em 2 min": a.m.agora().Add(2 * time.Minute),
		"181 dias": a.m.agora().Add(181 * 24 * time.Hour),
	} {
		resp := a.chamar(t, http.MethodPost, rota, "atend-a", corpoRetorno(quando))
		_, detalhe := lerProblema(t, resp.Body.Bytes())
		quero := "Agora é 29/10/2026 10:00 (horário de Brasília); a faixa válida vai de 29/10/2026 10:05 (horário de Brasília) a 27/04/2027 10:00"
		if resp.Code != http.StatusUnprocessableEntity || !strings.HasPrefix(detalhe, quero) {
			t.Errorf("%s: %d %q", nome, resp.Code, detalhe)
		}
	}
}

func TestRetornoHTTP_SemSessaoEOutroTenant(t *testing.T) {
	a := ambienteDoRetorno(t)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	rota := "/v1/conversas/" + conv.String() + "/retorno"
	if resp := a.chamar(t, http.MethodGet, rota, "", ""); resp.Code != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", resp.Code)
	}
	quando := a.m.agora().Add(48 * time.Hour)
	if resp := a.chamar(t, http.MethodPost, rota, "admin-b", corpoRetorno(quando)); resp.Code != http.StatusNotFound {
		t.Errorf("agendar na conversa do A pelo B = %d %s, quero 404", resp.Code, resp.Body)
	}
	if resp := a.chamar(t, http.MethodPost, rota, "admin-a", corpoRetorno(quando)); resp.Code != http.StatusCreated {
		t.Fatalf("agendar = %d %s", resp.Code, resp.Body)
	}
	casos := []struct{ metodo, caminho, corpo string }{
		{http.MethodGet, rota, ""},
		{http.MethodPatch, rota, corpoRetorno(quando)},
		{http.MethodPost, rota + "/cancelar", `{"motivo":"x"}`},
	}
	for _, c := range casos {
		if resp := a.chamar(t, c.metodo, c.caminho, "admin-b", c.corpo); resp.Code != http.StatusNotFound && resp.Code != http.StatusNoContent {
			t.Errorf("%s %s pelo B = %d, quero sem acesso", c.metodo, c.caminho, resp.Code)
		}
	}
	if resp := a.chamar(t, http.MethodGet, rota, "admin-a", ""); resp.Code != http.StatusOK {
		t.Errorf("o retorno do A sumiu: %d", resp.Code)
	}
}

// Cenário 10: assumir pela caixa, com o gancho ligado como o main liga, cancela o vivo na mesma transação, com o motivo
// e quem assumiu; devolver depois não revive. O assumir de outro escritório dá 404 e não toca nele.
func TestRetorno_AssumirCancela(t *testing.T) {
	a := ambienteDoRetorno(t)
	fila, err := river.NewClient(riverpgxv5.New(a.pool), &river.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conversas := conversa.New(a.pool, nil)
	conversas.QuandoAssumir(CancelarAoAssumir)
	rotas := append(a.m.RotasRetorno(a.sessoes, fila), conversas.RotasCaixa(a.sessoes, usuario.New(a.pool).Nomes)...)
	a.h = servidor.New(nil, "dev", rotas...)
	conv := conversaDoRetorno(t, a.pool, a.tenantA)
	base := "/v1/conversas/" + conv.String()
	if resp := a.chamar(t, http.MethodPost, base+"/retorno", "atend-a", corpoRetorno(a.m.agora().Add(48*time.Hour))); resp.Code != http.StatusCreated {
		t.Fatalf("agendar = %d %s", resp.Code, resp.Body)
	}
	if resp := a.chamar(t, http.MethodPost, base+"/assumir", "admin-b", ""); resp.Code != http.StatusNotFound {
		t.Fatalf("assumir pelo B = %d, quero 404", resp.Code)
	}
	if resp := a.chamar(t, http.MethodGet, base+"/retorno", "atend-a", ""); resp.Code != http.StatusOK {
		t.Fatalf("o assumir do B cancelou o retorno do A: %d", resp.Code)
	}
	if resp := a.chamar(t, http.MethodPost, base+"/assumir", "atend-a", ""); resp.Code != http.StatusOK {
		t.Fatalf("assumir = %d %s", resp.Code, resp.Body)
	}
	if resp := a.chamar(t, http.MethodPost, base+"/devolver", "atend-a", ""); resp.Code != http.StatusOK {
		t.Fatalf("devolver = %d %s", resp.Code, resp.Body)
	}
	if resp := a.chamar(t, http.MethodGet, base+"/retorno", "atend-a", ""); resp.Code != http.StatusNoContent {
		t.Errorf("depois de assumir e devolver = %d, quero 204", resp.Code)
	}
	var motivo string
	var por pgtype.UUID
	err = a.pool.QueryRow(t.Context(), `SELECT motivo_cancelamento, cancelado_por_usuario FROM retornos
		WHERE tenant_id = $1 AND conversa_id = $2`, a.tenantA, conv).Scan(&motivo, &por)
	if err != nil || motivo != canceladoEquipe.texto || por != a.sessoes["atend-a"].UsuarioID {
		t.Errorf("motivo = %q, por = %v (%v)", motivo, por, err)
	}
}
