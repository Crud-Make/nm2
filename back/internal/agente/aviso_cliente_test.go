package agente

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

const convite = "Se quiser saber mais, é só responder esta mensagem."

// horaUtil é quarta-feira, 10 h em São Paulo.
var horaUtil = time.Date(2026, 10, 28, 13, 0, 0, 0, time.UTC)

type cenarioAviso struct {
	*cenario
	contato, proc   pgtype.UUID
	cnj             string
	templateAchado  bool
	janelaAberta    bool
	classificadorDe string
}

func novoCenarioAviso(t *testing.T, janelaAberta bool) *cenarioAviso {
	t.Helper()
	c := &cenarioAviso{cenario: novoCenario(t), janelaAberta: janelaAberta, classificadorDe: semVeto}
	c.ligarPapeis(t, PapelLeitor, PapelAvisoCliente)
	c.exec(t, `UPDATE versoes_agente v SET instrucoes = $2 FROM agentes a
		WHERE a.tenant_id = $1 AND a.papel = 'aviso_cliente' AND v.id = a.versao_publicada_id`, c.tenant, convite)
	c.contato = c.novoContato(t, "Maria Souza")
	c.proc, c.cnj = c.novoProcesso(t, c.contato)
	c.exec(t, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em, canal_whatsapp_id, janela_aberta_ate)
		VALUES ($1, $2, 'whatsapp', now(), $3, now() + CASE WHEN $4 THEN interval '1 hour' ELSE interval '-1 hour' END)`,
		c.tenant, c.contato, c.numero, janelaAberta)
	return c
}

func (c *cenarioAviso) montar() *AvisoCliente {
	tpl := func(context.Context, pgtype.UUID) (conversa.Modelo, bool, error) {
		return conversa.Modelo{
			Nome: "novidade_processo", Idioma: "pt_BR", Situacao: "aprovado", Suportado: true,
			Texto: "Novidade no processo final {{1}}: {{2}}", Variaveis: []string{"1", "2"},
		}, c.templateAchado, nil
	}
	a := NewAvisoCliente(Dependencias{Pool: c.pool, Modelo: classificador{c.classificadorDe}, Conversas: c.turno.Conversas}, tpl)
	a.agora = func() time.Time { return horaUtil }
	return a
}

// lida grava a leitura como o Leitor grava.
func (c *cenarioAviso) lida(t *testing.T, tipo, resumo string) pgtype.UUID {
	t.Helper()
	mov := c.novaMovimentacao(t, c.proc, "texto")
	c.exec(t, `INSERT INTO leituras_movimentacao (tenant_id, movimentacao_id, situacao, tipo, resumo_equipe, resumo_cliente)
		VALUES ($1, $2, 'lida', $3, 'equipe', $4)`, c.tenant, mov, tipo, resumo)
	return mov
}

func (c *cenarioAviso) avisar(t *testing.T, a *AvisoCliente, tenant, mov pgtype.UUID) error {
	t.Helper()
	job := &river.Job[processo.AvisarMovimentacaoArgs]{JobRow: &rivertype.JobRow{Attempt: 1, MaxAttempts: 5},
		Args: processo.AvisarMovimentacaoArgs{TenantID: tenant.String(), MovimentacaoID: mov.String()}}
	return a.Work(t.Context(), job)
}

func (c *cenarioAviso) avisadas(t *testing.T) int {
	t.Helper()
	return c.contar(t, `SELECT count(*) FROM leituras_movimentacao WHERE tenant_id = $1 AND avisada_em IS NOT NULL`, c.tenant)
}

// Cenários 30, 31 e 35: na janela, texto livre com o número final e o resumo; repetir não manda de novo.
func TestAviso_MandaANovidadeUmaVez(t *testing.T) {
	c := novoCenarioAviso(t, true)
	a := c.montar()
	mov := c.lida(t, "despacho", "O juiz pediu documentos ao escritório.")
	for range 2 {
		if err := c.avisar(t, a, c.tenant, mov); err != nil {
			t.Fatal(err)
		}
	}
	quero := "Houve uma novidade no seu processo final " + processo.NumeroFinal(c.cnj) +
		": O juiz pediu documentos ao escritório.\n\n" + convite
	if got := c.meta.enviados(); !slices.Equal(got, []string{quero}) {
		t.Errorf("enviados = %q, quero %q", got, quero)
	}
	if n := c.avisadas(t); n != 1 {
		t.Errorf("avisadas = %d, quero 1", n)
	}
}

// Cenário 34: duas do mesmo processo no mesmo dia viram uma mensagem só.
func TestAviso_VariasDoDiaViramUma(t *testing.T) {
	c := novoCenarioAviso(t, true)
	a := c.montar()
	primeira := c.lida(t, "juntada", "Foi juntado um documento.")
	segunda := c.lida(t, "despacho", "O juiz deu andamento.")
	for _, mov := range []pgtype.UUID{primeira, segunda} {
		if err := c.avisar(t, a, c.tenant, mov); err != nil {
			t.Fatal(err)
		}
	}
	got := c.meta.enviados()
	if len(got) != 1 || !strings.Contains(got[0], "- Foi juntado um documento.\n- O juiz deu andamento.") {
		t.Errorf("enviados = %q, quero uma mensagem com as duas", got)
	}
	if n := c.avisadas(t); n != 2 {
		t.Errorf("avisadas = %d, quero 2", n)
	}
}

// Cenário 32: sentença e acórdão não vão pelo robô; a Central pede ao advogado.
func TestAviso_SentencaVaiAoAdvogado(t *testing.T) {
	c := novoCenarioAviso(t, true)
	mov := c.lida(t, "sentenca", "Saiu a sentença.")
	if err := c.avisar(t, c.montar(), c.tenant, mov); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); len(got) != 0 {
		t.Errorf("enviou a sentença: %q", got)
	}
	if avisos := c.avisosDoTipo(t, "falar_com_cliente"); len(avisos) != 1 || !strings.Contains(avisos[0], "sentença") {
		t.Errorf("avisos = %q", avisos)
	}
}

// Cenário 34: fora das 8 h às 20 h ou fora de dia útil, o job espera sem gastar tentativa e não envia.
func TestAviso_ForaDoHorarioReagenda(t *testing.T) {
	for nome, hora := range map[string]time.Time{
		"noite":  time.Date(2026, 10, 28, 23, 30, 0, 0, time.UTC), // 20h30 em São Paulo
		"sábado": time.Date(2026, 10, 31, 13, 0, 0, 0, time.UTC),
	} {
		t.Run(nome, func(t *testing.T) {
			c := novoCenarioAviso(t, true)
			a := c.montar()
			a.agora = func() time.Time { return hora }
			err := c.avisar(t, a, c.tenant, c.lida(t, "despacho", "Andamento."))
			if !errors.As(err, new(*rivertype.JobSnoozeError)) || len(c.meta.enviados()) != 0 || c.avisadas(t) != 0 {
				t.Errorf("erro = %v, enviados %q; quero soneca sem envio", err, c.meta.enviados())
			}
		})
	}
}

func TestEsperaDoHorario(t *testing.T) {
	casos := map[string]struct {
		agora time.Time
		quero time.Duration
	}{
		"dentro":           {horaUtil, 0},
		"antes das 8":      {time.Date(2026, 10, 28, 10, 0, 0, 0, time.UTC), 60 * time.Minute},
		"depois das 20":    {time.Date(2026, 10, 28, 23, 0, 0, 0, time.UTC), 12 * time.Hour},
		"sexta à noite":    {time.Date(2026, 11, 6, 23, 0, 0, 0, time.UTC), 60 * time.Hour},
		"feriado nacional": {time.Date(2026, 11, 2, 13, 0, 0, 0, time.UTC), 22 * time.Hour}, // Finados
	}
	for nome, c := range casos {
		if got := esperaDoHorario(c.agora); got != c.quero {
			t.Errorf("%s: espera = %s, quero %s", nome, got, c.quero)
		}
	}
}

// Cenário 33: fora da janela, sem template aprovado não envia e avisa; com ele, sai o template.
func TestAviso_ForaDaJanela(t *testing.T) {
	c := novoCenarioAviso(t, false)
	mov := c.lida(t, "despacho", "O juiz deu andamento.")
	if err := c.avisar(t, c.montar(), c.tenant, mov); err != nil {
		t.Fatal(err)
	}
	if len(c.meta.enviados()) != 0 || c.avisadas(t) != 0 || len(c.avisosDoTipo(t, "aviso_sem_template")) != 1 {
		t.Fatalf("sem template: enviados %q, avisadas %d, avisos %q", c.meta.enviados(), c.avisadas(t), c.avisosDoTipo(t, "aviso_sem_template"))
	}
	c.templateAchado = true
	if err := c.avisar(t, c.montar(), c.tenant, mov); err != nil {
		t.Fatal(err)
	}
	quero := "Novidade no processo final " + processo.NumeroFinal(c.cnj) + ": O juiz deu andamento."
	if got := c.meta.enviados(); !slices.Equal(got, []string{quero}) || c.avisadas(t) != 1 {
		t.Errorf("com template: enviados %q, quero %q", got, quero)
	}
}

// Cenário 35 (spec 008) e vetos da 018: bloqueado não recebe; promessa vetada vai ao advogado e a marca volta.
func TestAviso_BloqueadoEVetado(t *testing.T) {
	c := novoCenarioAviso(t, true)
	mov := c.lida(t, "despacho", "Andamento.")
	c.emTx(t, func(tx pgx.Tx) error { return contato.Bloquear(t.Context(), tx, c.tenant, c.contato, pgtype.UUID{}) })
	if err := c.avisar(t, c.montar(), c.tenant, mov); err != nil || len(c.meta.enviados()) != 0 {
		t.Fatalf("bloqueado: erro %v, enviados %q", err, c.meta.enviados())
	}
	// Spec 051, cenário 3: a leitura fecha e a equipe recebe aviso informativo para avisar por fora.
	atencao := c.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'falar_com_cliente'
		AND gravidade = 'atencao' AND ref_tipo = 'processo' AND ref_id = $2`, c.tenant, c.proc)
	criticos := c.contar(t, `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND gravidade = 'critico'`, c.tenant)
	if c.avisadas(t) != 1 || atencao != 1 || criticos != 0 {
		t.Errorf("bloqueado: avisadas %d, avisos atencao %d, criticos %d", c.avisadas(t), atencao, criticos)
	}
	v := novoCenarioAviso(t, true)
	v.classificadorDe = `{"promessaJuridica": true, "negaSerAutomatico": false}`
	if err := v.avisar(t, v.montar(), v.tenant, v.lida(t, "decisao", "Vamos ganhar a causa.")); err != nil {
		t.Fatal(err)
	}
	if len(v.meta.enviados()) != 0 || v.avisadas(t) != 0 || len(v.avisosDoTipo(t, "falar_com_cliente")) != 1 {
		t.Errorf("vetado: enviados %q, avisadas %d", v.meta.enviados(), v.avisadas(t))
	}
}

// Cenários 23 e 37: o Aviso sem o Leitor ligado não manda; o job com o escritório B não toca no A.
func TestAviso_SoComOLeitorEDoProprioEscritorio(t *testing.T) {
	c := novoCenarioAviso(t, true)
	mov := c.lida(t, "despacho", "Andamento.")
	b := novoCenarioAviso(t, true)
	err := b.avisar(t, b.montar(), b.tenant, mov)
	if !errors.As(err, new(*rivertype.JobCancelError)) {
		t.Errorf("outro escritório: erro = %v, quero cancelar", err)
	}
	c.exec(t, `UPDATE agentes SET ligado = false WHERE tenant_id = $1 AND papel = 'leitor_movimentacoes'`, c.tenant)
	if err := c.avisar(t, c.montar(), c.tenant, mov); !errors.As(err, new(*rivertype.JobSnoozeError)) {
		t.Fatalf("sem o Leitor: erro = %v, quero soneca (spec 027, cenário 5)", err)
	}
	if len(c.meta.enviados()) != 0 || len(b.meta.enviados()) != 0 || c.avisadas(t) != 0 {
		t.Errorf("enviou: %q %q", c.meta.enviados(), b.meta.enviados())
	}
}

// Cenários 29a e 32: a sentença lida antes de haver cliente; ligar depois leva a notícia ao advogado, não ao cliente.
func TestAviso_LigarDepoisPassaASentencaAoAdvogado(t *testing.T) {
	c := novoCenarioAviso(t, true)
	c.proc, c.cnj = c.novoProcesso(t, pgtype.UUID{})
	mov := c.lida(t, "sentenca", "Saiu a sentença.")
	if _, err := processo.LigarAoCliente(t.Context(), c.pool, c.fila, c.tenant, c.proc, c.contato); err != nil {
		t.Fatal(err)
	}
	var naFila string
	err := c.pool.QueryRow(t.Context(), `SELECT args->>'movimentacao_id' FROM river_job
		WHERE kind = 'movimentacao.avisar' AND args->>'tenant_id' = $1`, c.tenant.String()).Scan(&naFila)
	if err != nil || naFila != mov.String() {
		t.Fatalf("job da sentença na fila = %q (%v), quero %s", naFila, err, mov)
	}
	if err := c.avisar(t, c.montar(), c.tenant, mov); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); len(got) != 0 {
		t.Errorf("enviou a sentença ao cliente: %q", got)
	}
	if avisos := c.avisosDoTipo(t, "falar_com_cliente"); len(avisos) != 1 || !strings.Contains(avisos[0], "sentença") {
		t.Errorf("avisos ao advogado = %q", avisos)
	}
}
