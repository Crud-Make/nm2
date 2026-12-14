package painel

import (
	"slices"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
)

// Spec 072: frases do Jurídico e do Empresarial, meta, comprovantes, fio, próximas parcelas e isolamento de tenant.

func TestFrasesJuridico(t *testing.T) {
	agora := time.Date(2026, 10, 15, 12, 0, 0, 0, fusoSP)
	doDia := []audiencia.DoPainel{{Inicio: agora.Add(-2 * time.Hour)}, {Inicio: agora.Add(3 * time.Hour)}}
	got := frasesJuridico(agora, doDia, Contadores{Pendentes: 3, PrazoFatal: 1})
	quero := []string{"2 audiências hoje — a próxima às 15:00", "1 prazo fatal pede atenção", "3 tarefas pendentes na sua lista"}
	if !slices.Equal(got, quero) {
		t.Errorf("frases = %q", got)
	}
	if got := frasesJuridico(agora, doDia[:1], Contadores{}); !slices.Equal(got, []string{"1 audiência hoje — todas já passaram"}) {
		t.Errorf("só passadas = %q", got)
	}
	if got := frasesJuridico(agora, nil, Contadores{}); !slices.Equal(got, []string{"Tudo em dia — nenhuma pendência por aqui"}) {
		t.Errorf("sem nada = %q", got)
	}
}

func TestFrasesEmpresarial(t *testing.T) {
	pct := int64(42)
	p := Empresarial{Periodo: "mensal", Entrou: Entrou{Centavos: 123456789}, Curva: Curva{PctMeta: &pct},
		ContatosNovos: ContatosNovos{Periodo: 1}, EmAtraso: EmAtraso{Centavos: 5000, Parcelas: 1}, AConferir: make([]AConferir, 2)}
	quero := []string{"R$ 1.234.567,89 entraram neste mês", "42% da meta do mês já foi batida", "1 contato novo chegou no período",
		"R$ 50,00 em atraso para cobrar", "2 comprovantes esperando conferência"}
	if got := frases(p); !slices.Equal(got, quero) {
		t.Errorf("frases = %q", got)
	}
	if got := frases(Empresarial{Periodo: "semanal"}); !slices.Equal(got, []string{"Nada entrou nesta semana ainda"}) {
		t.Errorf("sem dado = %q (frase sem dado não aparece)", got)
	}
}

func TestSerieDoFio(t *testing.T) {
	d := func(s string) time.Time { x, _ := time.Parse(time.DateOnly, s); return x }
	s := serieDoFio("mensal", d("2026-03-01"), d("2026-03-31"))
	if s[0].inicio != d("2025-10-01") || s[4].fim != d("2026-02-28") {
		t.Errorf("mensal = %+v", s)
	}
	s = serieDoFio("semanal", d("2026-10-12"), d("2026-10-18"))
	if s[4] != (intervalo{d("2026-10-05"), d("2026-10-11")}) || s[0].inicio != d("2026-09-07") {
		t.Errorf("semanal = %+v", s)
	}
	if p := pctDaMeta(150000, new(int64(300000))); p == nil || *p != 50 {
		t.Errorf("pct = %v", p)
	}
}

// semearFinanceiro põe meta, comprovantes (um novo, um conferido, um descartado, um do mês anterior) e um recebimento.
func semearFinanceiro(t *testing.T, m mesa, e string) {
	t.Helper()
	tenant := m.sessoes[e].TenantID
	inserir(t, m.pool, `INSERT INTO metas_financeiras (tenant_id, periodo, inicio, valor_alvo_centavos)
		VALUES ($1, 'mensal', '2026-10-01', 300000) RETURNING id`, tenant)
	inserir(t, m.pool, `INSERT INTO conversas (tenant_id, contato_id, canal, ultima_mensagem_em)
		SELECT $1, id, 'whatsapp', now() FROM contatos WHERE tenant_id = $1 LIMIT 1 RETURNING id`, tenant)
	for i, c := range [][2]string{{"novo", "2026-10-14 10:00-03"}, {"confirmado", "2026-10-03 10:00-03"},
		{"descartado", "2026-10-04 10:00-03"}, {"confirmado", "2026-09-20 10:00-03"}} {
		inserir(t, m.pool, `WITH ct AS (SELECT id FROM contatos WHERE tenant_id = $1 LIMIT 1),
			cv AS (SELECT cv.id FROM conversas cv JOIN ct ON cv.contato_id = ct.id WHERE cv.tenant_id = $1 LIMIT 1),
			mg AS (INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
				SELECT $1, id, 'whatsapp', 'wamid.' || uuidv7(), 'entrada', 'image', '{}', 'recebida', now() FROM cv RETURNING id)
			INSERT INTO comprovantes (tenant_id, contato_id, mensagem_id, valor_centavos, confianca, situacao, decidido_em, recebido_em)
			SELECT $1, ct.id, mg.id, $2, 'alta', $3::text, CASE WHEN $3::text <> 'novo' THEN now() END, $4::timestamptz
			FROM ct, mg RETURNING id`, tenant, int64(1000*(i+1)), c[0], c[1])
	}
	inserir(t, m.pool, `INSERT INTO recebimentos (tenant_id, tipo, cliente_id, valor_centavos)
		VALUES ($1, 'judicial', (SELECT id FROM clientes WHERE tenant_id = $1 LIMIT 1), 70000) RETURNING id`, tenant)
}

func TestVerEmpresarial_MetaComprovantesEParcelas(t *testing.T) {
	m := novaMesa(t)
	for _, e := range []string{"a", "b"} {
		inserir(t, m.pool, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente') RETURNING id`, m.sessoes[e].TenantID)
		semearFinanceiro(t, m, e)
	}
	// o contato nasce com now(); o relógio do teste é outubro, então ele entra no fio pela data fixa
	inserir(t, m.pool, `UPDATE contatos SET criado_em = '2026-10-10 12:00-03' WHERE tenant_id = $1 RETURNING id`, m.sessoes["a"].TenantID)
	agora := time.Date(2026, 10, 15, 15, 0, 0, 0, fusoSP)
	p, err := VerEmpresarial(t.Context(), m.pool, m.nomes, m.sessoes["a"], "mensal", agora)
	if err != nil {
		t.Fatal(err)
	}
	if c := p.Curva; c.AlvoCentavos == nil || *c.AlvoCentavos != 300000 || c.PctMeta == nil || *c.PctMeta != 50 {
		t.Errorf("meta = %v %v", c.AlvoCentavos, c.PctMeta)
	}
	conferirComprovantes(t, p)
	if len(p.ProximasParcelas) != 1 || p.ProximasParcelas[0].Vencimento != "2026-10-18" ||
		p.ProximasParcelas[0].Centavos != 20000 || p.ProximasParcelas[0].Cliente != "Maria" {
		t.Errorf("próximas parcelas = %+v", p.ProximasParcelas)
	}
	if len(p.ContatosNovos.Fio) != 6 || len(p.Saudacao.Frases) != 5 {
		t.Errorf("contatos = %+v frases = %q", p.ContatosNovos, p.Saudacao.Frases)
	}
}

func TestVerJuridico_FrasesDetalhesERecebimentos(t *testing.T) {
	m := novaMesa(t)
	admin := semearJuridico(t, m, "a")
	inserir(t, m.pool, `INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo)
		VALUES ($1, 'teste_068', 'atencao', 'Aviso', 'Corpo') RETURNING id`, admin.TenantID)
	semearJuridico(t, m, "b")
	semearFinanceiro(t, m, "a")
	semearFinanceiro(t, m, "b")
	inserir(t, m.pool, `UPDATE tarefas SET prioridade = 'alta', cliente_id = (SELECT id FROM clientes WHERE tenant_id = $1 LIMIT 1),
		processo_id = (SELECT id FROM processos WHERE tenant_id = $1 LIMIT 1) WHERE tenant_id = $1 RETURNING id`, admin.TenantID)
	p, err := VerJuridico(t.Context(), m.pool, m.nomes, admin, agoraJuridico)
	if err != nil {
		t.Fatal(err)
	}
	quero := []string{"1 audiência hoje — todas já passaram", "3 prazos fatais pedem atenção", "4 tarefas pendentes na sua lista"}
	if !slices.Equal(p.Frases, quero) {
		t.Errorf("frases = %q", p.Frases)
	}
	if r := p.Escritorio.RecebimentosAguardando; r == nil || *r != (RecebimentosAguardando{Total: 1, Centavos: 70000}) {
		t.Errorf("recebimentos = %+v (outro tenant somado?)", r)
	}
	x := p.Tarefas[0]
	if x.Prioridade != "alta" || x.Cliente == nil || x.Cliente.Nome != "Cliente" || x.NumeroProcesso == "" {
		t.Errorf("tarefa = %+v", x)
	}
	if !slices.ContainsFunc(p.Tarefas, func(t TarefaDoPainel) bool { return t.Responsavel != nil && t.Responsavel.Nome == "Ana Lima" }) {
		t.Errorf("nenhuma tarefa com responsável: %+v", p.Tarefas)
	}
	if len(p.Avisos) != 1 || p.Avisos[0].Corpo != "Corpo" || p.Avisos[0].CriadoEm == "" {
		t.Errorf("avisos = %+v", p.Avisos)
	}
}

func conferirComprovantes(t *testing.T, p Empresarial) {
	t.Helper()
	c := p.Comprovantes
	if c.Total != 2 || c.Conferidos != 1 || c.SomaCentavos != 3000 || len(c.Fio) != 6 || c.Fio[4] != 1 ||
		c.Variacao == nil || *c.Variacao != 100 {
		t.Errorf("comprovantes = %+v (outro tenant ou descartado somado?)", c)
	}
	if len(p.AConferir) != 1 || p.AConferir[0].Cliente != "Maria" || p.AConferir[0].ValorCentavos != 1000 {
		t.Errorf("a conferir = %+v", p.AConferir)
	}
}
