package tarefa

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 051-A pelas rotas: evento é tarefa com tipo, início e duração; filtros do período; números; 401 e tenant.

func TestAgenda_401(t *testing.T) {
	m := novaMesa(t)
	if st, _ := m.pedir(t, "", http.MethodGet, "/v1/agenda/numeros", ""); st != http.StatusUnauthorized {
		t.Errorf("números sem sessão = %d, quero 401", st)
	}
}

// Cenários 5 a 7 e decisão 2: criar evento, padrão de 30 min, filtrar pelo período e pelo tipo, limpar o início.
func TestAgenda_EventoEPeriodo(t *testing.T) {
	m := novaMesa(t)
	amanha := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Second)
	inicio := amanha.Format(time.RFC3339)
	id := m.nova(t, "a", `{"descricao":"Ligar para a cliente","tipo":"ligacao","inicio":"`+inicio+`","linkReuniao":"https://meet.example/x"}`)
	st, d := m.pedir(t, "a", http.MethodGet, "/v1/tarefas/"+id, "")
	if st != http.StatusOK || d["tipo"] != "ligacao" || !mesmoInstante(d["inicio"], amanha) || d["duracaoMin"] != float64(30) || d["linkReuniao"] != "https://meet.example/x" {
		t.Fatalf("ver evento = %d %v", st, d)
	}
	m.nova(t, "a", `{"descricao":"Sem hora"}`)
	periodo := "?de=" + url.QueryEscape(amanha.Add(-time.Hour).Format(time.RFC3339)) + "&ate=" + url.QueryEscape(amanha.Add(time.Hour).Format(time.RFC3339))
	for caminho, quero := range map[string]float64{periodo: 1, periodo + "&tipo=ligacao": 1, periodo + "&tipo=reuniao": 0, "": 2} {
		if st, d := m.pedir(t, "a", http.MethodGet, "/v1/tarefas"+caminho, ""); st != http.StatusOK || d["total"] != quero {
			t.Errorf("listar %q = %d total %v, quero %v", caminho, st, d["total"], quero)
		}
	}
	if st, d := m.pedir(t, "b", http.MethodGet, "/v1/tarefas"+periodo, ""); st != http.StatusOK || d["total"] != float64(0) {
		t.Errorf("B no período do A = %d %v, quero 0", st, d)
	}
	for _, q := range []string{"?tipo=festa", "?de=ontem"} {
		if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/tarefas"+q, ""); st != http.StatusBadRequest {
			t.Errorf("filtro %s = %d, quero 400", q, st)
		}
	}
}

// Editar o evento: null tira da grade; o B não edita o do A.
func TestAgenda_EditarEvento(t *testing.T) {
	m := novaMesa(t)
	id := m.nova(t, "a", `{"descricao":"Ligar","tipo":"ligacao","inicio":"`+time.Now().UTC().Format(time.RFC3339)+`"}`)
	if st, d := m.pedir(t, "a", http.MethodPatch, "/v1/tarefas/"+id, `{"inicio":null,"tipo":"compromisso","duracaoMin":90}`); st != http.StatusOK || d["inicio"] != nil || d["tipo"] != "compromisso" || d["duracaoMin"] != float64(90) {
		t.Errorf("editar evento = %d %v", st, d)
	}
	if st, _ := m.pedir(t, "b", http.MethodPatch, "/v1/tarefas/"+id, `{"tipo":"reuniao"}`); st != http.StatusNotFound {
		t.Errorf("B edita evento do A = %d, quero 404", st)
	}
	semHora := m.nova(t, "a", `{"descricao":"Sem hora"}`)
	if st, d := m.pedir(t, "a", http.MethodPatch, "/v1/tarefas/"+semHora, `{"inicio":"`+time.Now().UTC().Format(time.RFC3339)+`"}`); st != http.StatusOK || d["duracaoMin"] != float64(30) {
		t.Errorf("início sem duração no PATCH = %d %v, quero 30 min (decisão 2)", st, d)
	}
	contatoB := m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, 'whatsapp', '5511999990001') RETURNING id`, m.tenant["b"])
	if st, _ := m.pedir(t, "a", http.MethodPatch, "/v1/tarefas/"+semHora, `{"contatoId":"`+contatoB.String()+`"}`); st != http.StatusNotFound {
		t.Errorf("PATCH com contato do B = %d, quero 404", st)
	}
}

// Cenário de falha "dado inválido" e isolamento: duração, tipo e contato de outro escritório.
func TestAgenda_EventoInvalido(t *testing.T) {
	m := novaMesa(t)
	contatoB := m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo) VALUES ($1, 'whatsapp', '5511999990000') RETURNING id`, m.tenant["b"])
	casos := map[string]int{
		`{"descricao":"x","duracaoMin":10}`:                         http.StatusUnprocessableEntity,
		`{"descricao":"x","tipo":"festa"}`:                          http.StatusUnprocessableEntity,
		`{"descricao":"x","inicio":"amanhã"}`:                       http.StatusUnprocessableEntity,
		`{"descricao":"x","linkReuniao":""}`:                        http.StatusUnprocessableEntity,
		`{"descricao":"x","contatoId":"nao-e-uuid"}`:                http.StatusBadRequest,
		`{"descricao":"x","contatoId":"` + contatoB.String() + `"}`: http.StatusNotFound,
	}
	for corpo, quero := range casos {
		if st, _ := m.pedir(t, "a", http.MethodPost, "/v1/tarefas", corpo); st != quero {
			t.Errorf("criar %s = %d, quero %d", corpo, st, quero)
		}
	}
}

// Cenário 3 e decisão 3: números do tenant no fuso de São Paulo; o B não conta o do A.
func TestAgenda_Numeros(t *testing.T) {
	m := novaMesa(t)
	daqui := func(d time.Duration) string { return time.Now().Add(d).UTC().Format(time.RFC3339) }
	m.nova(t, "a", `{"descricao":"Reunião com a cliente","tipo":"reuniao","inicio":"`+daqui(time.Minute)+`"}`)
	m.nova(t, "a", `{"descricao":"Atrasada","prazo":"`+daqui(-48*time.Hour)+`"}`)
	st, d := m.pedir(t, "a", http.MethodGet, "/v1/agenda/numeros", "")
	prox, _ := d["proximaReuniao"].(map[string]any)
	if st != http.StatusOK || d["atrasadas"] != float64(1) || prox["titulo"] != "Reunião com a cliente" {
		t.Fatalf("números do A = %d %v", st, d)
	}
	st, d = m.pedir(t, "b", http.MethodGet, "/v1/agenda/numeros", "")
	if st != http.StatusOK || d["hoje"] != float64(0) || d["atrasadas"] != float64(0) || d["proximaReuniao"] != nil {
		t.Errorf("números do B = %d %v, quero zerados", st, d)
	}
}

// A semana começa no domingo (startOfWeek ptBR do NM ONE) e o dia é o de São Paulo, não o do UTC.
func TestJanelas(t *testing.T) {
	quarta := time.Date(2026, 11, 5, 1, 0, 0, 0, time.UTC) // 4/11, 22 h em São Paulo
	hd, ha, sd, sa := janelas(quarta)
	if hd.Day() != 4 || ha.Sub(hd) != 24*time.Hour || sd.Weekday() != time.Sunday || sd.Day() != 1 || sa.Sub(sd) != 7*24*time.Hour {
		t.Errorf("janelas = %v %v %v %v", hd, ha, sd, sa)
	}
}

// expedienteDas10 aceita só o evento que começa às 10h (no fuso de quem chama); a regra real é da agenda.
type expedienteDas10 struct{}

func (expedienteDas10) NoExpediente(_ context.Context, _ pgx.Tx, _ pgtype.UUID, inicio time.Time, _ int) (bool, error) {
	return inicio.Hour() == 10, nil
}

// Agente integrado: o agente marca ligação amanhã às 10h, mas nunca audiência nem fora do horário de atendimento.
func TestCriarPeloAgente_Evento(t *testing.T) {
	m := novaMesa(t)
	ctx := t.Context()
	amanha := time.Now().Add(24 * time.Hour)
	inicio := pgtype.Timestamptz{Time: time.Date(amanha.Year(), amanha.Month(), amanha.Day(), 10, 0, 0, 0, time.Local), Valid: true}
	p := Pedido{Origem: OrigemAgenteTarefas, ChaveOrigem: "ligacao:1", Motivo: "Cliente pediu retorno", Descricao: "Ligar para a cliente",
		Evento: Evento{Tipo: pgtype.Text{String: "ligacao", Valid: true}, Inicio: inicio}, Expediente: expedienteDas10{}}
	var id pgtype.UUID
	err := pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) (err error) { id, _, err = CriarPeloAgente(ctx, tx, m.tenant["a"], p); return err })
	if tr, errVer := Ver(ctx, m.pool, m.tenant["a"], id); err != nil || errVer != nil || tr.Tipo != "ligacao" || tr.Inicio == nil || tr.DuracaoMin == nil || *tr.DuracaoMin != 30 {
		t.Fatalf("agente marca ligação = %v %v %+v", err, errVer, tr)
	}
	for nome, c := range map[string]struct {
		p    Pedido
		erro error
	}{"3h da manhã": {comInicio(p, "fora:1", 3), ErrForaDoExpediente}, "sem expediente": {semExpediente(p, "fora:2"), ErrSemExpediente}} {
		err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error { _, _, err := CriarPeloAgente(ctx, tx, m.tenant["a"], c.p); return err })
		if !errors.Is(err, c.erro) || !errors.Is(err, ErrPedidoInvalido) {
			t.Errorf("agente marca %s = %v, quero %v", nome, err, c.erro)
		}
	}
	var n int
	if err := m.pool.QueryRow(ctx, `SELECT count(*) FROM tarefas WHERE chave_origem LIKE 'fora:%'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("tarefas fora do horário gravadas = %d %v, quero 0", n, err)
	}
	p.ChaveOrigem, p.Tipo = "audiencia:1", pgtype.Text{String: "audiencia", Valid: true}
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error { _, _, err := CriarPeloAgente(ctx, tx, m.tenant["a"], p); return err })
	if !errors.Is(err, ErrPedidoInvalido) {
		t.Errorf("agente marca audiência = %v, quero ErrPedidoInvalido", err)
	}
}

func comInicio(p Pedido, chave string, hora int) Pedido {
	p.ChaveOrigem, p.Inicio.Time = chave, time.Date(p.Inicio.Time.Year(), p.Inicio.Time.Month(), p.Inicio.Time.Day(), hora, 0, 0, 0, time.Local)
	return p
}

func semExpediente(p Pedido, chave string) Pedido {
	p.ChaveOrigem, p.Expediente = chave, nil
	return p
}

// A API devolve o horário no fuso do servidor; o que vale é o instante, não o texto.
func mesmoInstante(v any, quero time.Time) bool {
	s, _ := v.(string)
	t, err := time.Parse(time.RFC3339, s)
	return err == nil && t.Equal(quero)
}
