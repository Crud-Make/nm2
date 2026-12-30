package dossie

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/importada/importadateste"
)

func oQueFoiFeito(h Historico) (out []string) {
	for _, f := range h.Feito.Itens {
		out = append(out, f.Quando[:10]+" "+f.Tipo+": "+f.OQue+" ["+f.Quem+"]")
	}
	return out
}

// Spec 115, item 14b: cada fato uma vez, do mais novo ao mais velho, com quem fez; o andamento do e-mail não é
// providência, e a senha do comentário sai como o marcador.
func TestLer_HistoricoCompleto(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	h := c.ler(t, c.admin, "maria sou")
	bruto, _ := json.Marshal(h)
	if strings.Contains(string(bruto), "Segredo@123") {
		t.Fatalf("a senha saiu: %s", bruto)
	}
	fatos := oQueFoiFeito(h)
	quer := []string{
		"10/03/2026 andamento: Processo 5001234-56.2026.4.04.7000: Intimação para réplica []",
		"05/03/2026 comentário: Na tarefa “Protocolar o benefício”: ",
		"03/03/2026 pendência resolvida: Pendência resolvida: Conferir o endereço [Ana Souza]",
		"01/03/2026 tarefa concluída: Pedir CNIS [Ana Souza]",
		"28/02/2026 audiência: Audiência realizada: Conciliação [Ana Souza]",
		"15/02/2026 andamento: Processo 5001234-56.2026.4.04.7000: Petição inicial protocolada [Ana Souza]",
	}
	if len(fatos) != len(quer) || h.Feito.Total != len(quer) || !slices.EqualFunc(fatos, quer, strings.HasPrefix) {
		t.Errorf("feito (%d):\n%s", h.Feito.Total, strings.Join(fatos, "\n"))
	}
	if u := h.UltimaProvidencia; u == nil || u.Tipo != "comentário" || u.Quem != "Ana Souza" || u.Link != "/tarefas?aberto="+c.tarefa.String() {
		t.Errorf("última providência: %+v", u)
	}
	if p := h.Pasta; p.Nome != "Maria Souza" || p.Situacao != "em andamento" || p.Advogado != "Ana Souza" || p.ClienteDesde != "05/01/2026" ||
		p.Arquivada || p.Link != "/controladoria/"+c.maria.String() {
		t.Errorf("pasta: %+v", p)
	}
	t.Logf("%s", bruto)
}

func TestLer_OQueEstaAberto(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	h := c.ler(t, c.admin, "Maria Souza")
	if a := h.TarefasAbertas; a.Total != 1 || a.Itens[0].Titulo != "Protocolar o benefício" || a.Itens[0].DiasParada < 200 ||
		a.Itens[0].Prioridade != "alta" || !slices.Equal(a.Itens[0].Responsaveis, []string{"Ana Souza"}) {
		t.Errorf("tarefas abertas: %+v", a)
	}
	if p := h.Pendencias; p.Total != 1 || p.Itens[0].Texto != "Falta a procuração" || p.Itens[0].Quem != "Caco" || p.Itens[0].Desde != "20/02/2026" {
		t.Errorf("pendências: %+v", p)
	}
	if d := h.DocumentosFaltando; d.Total != 1 || d.Itens[0].Documento != "Laudo médico" || d.Itens[0].Barema != "BPC" {
		t.Errorf("documentos: %+v", d)
	}
	if p := h.Prazos; p.Total != 1 || p.Itens[0].FaltamDias != -2 || p.Itens[0].Processo != "5001234-56.2026.4.04.7000" {
		t.Errorf("prazos: %+v", p)
	}
	if a := h.ProximasAudiencias; a.Total != 1 || a.Itens[0].Tipo != "Una" || a.Itens[0].Advogado != "Ana Souza" {
		t.Errorf("próximas audiências: %+v", a)
	}
	if p := h.Processos; p.Total != 1 || p.Itens[0].UltimoAndamento != "10/03/2026" || p.Itens[0].ParteContraria != "INSS" {
		t.Errorf("processos: %+v", p)
	}
}

// O que a importação grava sozinha aparece no feito, com o ID do ClickUp, mas não é a última providência.
func TestLer_ImportacaoNaoEProvidencia(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	c.importado(t)
	h := c.ler(t, c.admin, "Maria Souza")
	if u := h.UltimaProvidencia; u == nil || u.Quando != "05/03/2026 10:00" {
		t.Errorf("última providência: %+v", u)
	}
	if h.Feito.Total != 9 || h.Feito.Itens[0].IDClickUp != "86antiga" || h.Feito.Itens[0].Quem != "" ||
		!strings.Contains(h.Feito.Itens[0].OQue, "a data é a da importação") || h.Feito.Itens[2].OQue != "Documento importado: CNIS.pdf" {
		t.Errorf("feito:\n%s", strings.Join(oQueFoiFeito(h), "\n"))
	}
	if a := h.TarefasAbertas; a.Total != 2 || a.Itens[1].IDClickUp != "86aberta" || a.Itens[0].IDClickUp != "" {
		t.Errorf("abertas: %+v", a)
	}
}

// Spec 102, cenário 16: a conclusão que a importação direta trouxe com a data do ClickUp é a última providência, sem autor; a
// que ficou com a hora da importação (a mesma do histórico do sistema) não é.
func TestLer_ConclusaoDoClickUpEProvidencia(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	c.gravar(t, `WITH t AS (INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, chave_origem, motivo, status, concluida_em, criada_em)
			VALUES ($1, $2, 'Protocolar recurso', 'importacao', '86comdata', 'Importada', 'concluida', '2026-04-01T13:00:00Z', '2026-01-10T13:00:00Z'),
				($1, $2, 'Sem data lá', 'importacao', '86semdata', 'Importada', 'concluida', '2026-12-02T13:00:00Z', '2026-01-10T13:00:00Z') RETURNING id)
		INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, depois, fonte, em)
		SELECT $1, id, 'status', '"concluida"', 'sistema', '2026-12-02T13:00:00Z' FROM t`, c.maria)
	h := c.ler(t, c.admin, "Maria Souza")
	if u := h.UltimaProvidencia; u == nil || u.Quando != "01/04/2026 10:00" || u.Quem != "" || u.OQue != "Protocolar recurso (no ClickUp, que não diz por quem)" {
		t.Errorf("última providência: %+v", u)
	}
	if f := h.Feito.Itens[0]; f.IDClickUp != "86semdata" || !strings.Contains(f.OQue, "a data é a da importação") {
		t.Errorf("sem data no ClickUp: %+v", f)
	}
}

// Spec 102, cenário 14: a passagem de status do ClickUp (pessoa sem autor) é providência com a data de lá, com o nome que a lista não
// tem mais; a primeira é o status em que a tarefa nasceu e não entra.
func TestLer_PassagemDoClickUpEProvidencia(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	antes := c.ler(t, c.admin, "Maria Souza").Feito.Total
	c.gravar(t, `WITH t AS (INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, chave_origem, motivo)
			VALUES ($1, $2, 'Protocolar recurso', 'importacao', '86passagem', 'Importada') RETURNING id)
		INSERT INTO tarefas_historico (tenant_id, tarefa_id, campo, antes, depois, fonte, em)
		SELECT $1, t.id, 'statusId', p.antes, p.depois, 'pessoa', p.em FROM t, (VALUES
			(NULL::jsonb, '"Entrada"'::jsonb, '2026-03-30T13:00:00Z'::timestamptz),
			('"Entrada"', '"Aguardando INSS"', '2026-04-02T13:00:00Z')) AS p (antes, depois, em)`, c.maria)
	h := c.ler(t, c.admin, "Maria Souza")
	if u := h.UltimaProvidencia; u == nil || u.Quando != "02/04/2026 10:00" || u.Quem != "" || u.IDClickUp != "86passagem" ||
		u.OQue != "Tarefa “Protocolar recurso”: passou para Aguardando INSS (no ClickUp, que não diz por quem)" || h.Feito.Total != antes+1 {
		t.Errorf("última providência: %+v, feito %d (antes %d)", u, h.Feito.Total, antes)
	}
}

// 30 gravações da importação mais novas não escondem a última providência, e o total conta o que ficou de fora.
func TestLer_TetoDoFeito(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	c.gravar(t, `INSERT INTO tarefas (tenant_id, cliente_id, descricao, origem, chave_origem, motivo, status, concluida_em, criada_em)
		SELECT $1, $2, 'Importada ' || n, 'importacao', 'clickup:86x' || n, 'Importada', 'concluida', '2026-12-02T13:00:00Z', '2026-12-02T13:00:00Z'
		FROM generate_series(1, 40) n`, c.maria)
	h := c.ler(t, c.admin, "Maria Souza")
	if h.Feito.Total != 46 || h.Feito.ForaDaLista != 16 || len(h.Feito.Itens) != 30 || h.UltimaProvidencia == nil || h.UltimaProvidencia.Tipo != "comentário" {
		t.Errorf("feito %d, fora %d, itens %d, última %+v", h.Feito.Total, h.Feito.ForaDaLista, len(h.Feito.Itens), h.UltimaProvidencia)
	}
}

func TestLer_AchaAPasta(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	for _, termo := range []string{"529.982.247-25", "5001234-56.2026.4.04.7000", "/controladoria/" + c.maria.String()} {
		if h := c.ler(t, c.admin, termo); h.Pasta == nil || h.Pasta.Nome != "Maria Souza" {
			t.Errorf("%s: %+v", termo, h)
		}
	}
	outro, _ := importadateste.EscritorioDoClickUp(t, c.pool)
	for termo, quem := range map[string]sessao.Identidade{"João": c.admin, "": c.admin, "Maria Souza": {TenantID: outro, Papel: sessao.Admin},
		"/controladoria/" + c.maria.String(): {TenantID: outro, Papel: sessao.Admin}} {
		if h, err := Ler(t.Context(), c.pool, quem, acervo.PedidoDoHistorico{Cliente: termo}); !errors.Is(err, acervo.ErrClienteNaoEncontrado) {
			t.Errorf("%q: %+v, %v; quer não encontrado", termo, h, err)
		}
	}
	c.gravar(t, `UPDATE clientes SET arquivado_em = now() WHERE tenant_id = $1 AND id = $2`, c.maria)
	if h := c.ler(t, c.admin, "Maria Souza"); !h.Pasta.Arquivada || h.Feito.Total != 6 {
		t.Errorf("arquivada: %+v", h.Pasta)
	}
}

// Homônimos: de cada um, o nome, o que separa os dois e o link; o link escolhido abre a pasta certa.
func TestLer_Homonimos(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	outra := c.id(t, `INSERT INTO clientes (tenant_id, nome, cpf_cnpj, advogado_id, criado_em)
		SELECT $1, 'Maria Souza', '111.444.777-35', id, '2026-03-02 12:00-03' FROM usuarios WHERE tenant_id = $1 AND id = $2 RETURNING id`, c.admin.UsuarioID)
	h := c.ler(t, c.admin, "Maria Souza")
	bruto, _ := json.Marshal(h)
	i := slices.IndexFunc(h.Candidatos, func(k Candidato) bool { return k.Link == "/controladoria/"+outra.String() })
	if len(h.Candidatos) != 2 || h.Pasta != nil || h.MaisCandidatos || i < 0 || strings.Contains(string(bruto), "111.444") || strings.Contains(string(bruto), "11144477735") {
		t.Fatalf("homônimos: %s", bruto)
	}
	if k := h.Candidatos[i]; k.CPFFinal != "7735" || k.Advogado == "" || k.ClienteDesde != "02/03/2026" || k == h.Candidatos[1-i] {
		t.Errorf("o que separa os dois: %+v", h.Candidatos)
	}
	h = c.ler(t, c.admin, "/controladoria/"+outra.String())
	if h.Pasta == nil || h.UltimaProvidencia != nil || h.Feito.Total != 0 || h.TarefasAbertas.Total != 0 || h.Pendencias.Total != 0 ||
		h.DocumentosFaltando.Total != 0 || h.Prazos.Total != 0 || h.ProximasAudiencias.Total != 0 || h.Processos.Total != 0 {
		t.Errorf("cliente sem nada: %+v", h)
	}
}

// Nome escrito de ouvido (item 13b): um só parecido abre a pasta dizendo qual é; mais de um vira pergunta; o nome certo não avisa.
func TestLer_NomeParecido(t *testing.T) {
	c := escritorio(t)
	if h := c.ler(t, c.admin, "Maria Sousa"); h.Pasta == nil || h.Pasta.Nome != "Maria Souza" ||
		h.Aviso != `Não achei "Maria Sousa"; o nome mais parecido é Maria Souza.` {
		t.Errorf("um parecido: %+v", h)
	}
	if h := c.ler(t, c.admin, "Maria Souza"); h.Aviso != "" {
		t.Errorf("nome certo avisou: %q", h.Aviso)
	}
	c.gravar(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Mariah Souza Lima')`)
	h := c.ler(t, c.admin, "Maria Sousa")
	if len(h.Candidatos) != 2 || h.Pasta != nil || !strings.HasSuffix(h.Aviso, "Qual deles é o certo?") || h.Candidatos[0].ClienteDesde == "" {
		t.Errorf("dois parecidos: %+v", h)
	}
}

// Espaço privado (055-A1): para quem está de fora a tarefa, o comentário e os totais são os de quem não a tem.
func TestLer_EspacoPrivado(t *testing.T) {
	c := escritorio(t)
	c.comHistorico(t)
	lista := c.id(t, `WITH e AS (INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'Diretoria', 'a', true) RETURNING id),
		p AS (INSERT INTO pastas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Casos', 'a' FROM e RETURNING espaco_id, id)
		INSERT INTO listas (tenant_id, espaco_id, pasta_id, nome, ordem) SELECT $1, espaco_id, id, 'Sigilosos', 'a' FROM p RETURNING id`)
	status := c.id(t, `INSERT INTO status_tarefa (tenant_id, lista_id, nome, grupo, ordem) VALUES ($1, $2, 'fazendo', 'ativo', 1) RETURNING id`, lista)
	c.gravar(t, `UPDATE tarefas SET lista_id = $2, status_id = $3 WHERE tenant_id = $1`, lista, status)
	fora, membro := importadateste.Atendente(t, c.pool, c.tenant), importadateste.Atendente(t, c.pool, c.tenant)
	c.gravar(t, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) SELECT $1, id, $2 FROM espacos WHERE tenant_id = $1`, membro.UsuarioID)
	for nome, caso := range map[string]struct {
		quem           sessao.Identidade
		feito, abertas int
		ultima         string
	}{
		"admin":  {c.admin, 6, 1, "comentário"},
		"membro": {membro, 6, 1, "comentário"},
		"fora":   {fora, 4, 0, "pendência resolvida"},
	} {
		h := c.ler(t, caso.quem, "Maria Souza")
		bruto, _ := json.Marshal(h)
		if h.Feito.Total != caso.feito || h.TarefasAbertas.Total != caso.abertas || h.UltimaProvidencia.Tipo != caso.ultima ||
			caso.abertas == 0 && (strings.Contains(string(bruto), "/tarefas") || strings.Contains(string(bruto), "Protocolar")) {
			t.Errorf("%s: %s", nome, bruto)
		}
	}
}
