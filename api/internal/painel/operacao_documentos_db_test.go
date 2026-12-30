package painel

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const checklistsPorFazer = "tarefas com item de checklist por fazer"

// checklist põe na tarefa um checklist com os itens por fazer, na ordem.
func (m *mesaOperacao) checklist(t *testing.T, tarefa pgtype.UUID, nome string, itens ...string) {
	t.Helper()
	inserir(t, m.pool, `WITH c AS (INSERT INTO checklists (tenant_id, tarefa_id, nome, ordem) SELECT tenant_id, id, $2, 'a' FROM tarefas WHERE id = $1 RETURNING tenant_id, id),
		i AS (INSERT INTO checklist_itens (tenant_id, checklist_id, texto, ordem)
			SELECT c.tenant_id, c.id, x.i, lpad(x.n::text, 3, '0') FROM c, unnest($3::text[]) WITH ORDINALITY x (i, n))
		SELECT id FROM c`, tarefa, nome, itens)
}

func (m *mesaOperacao) mudar(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := m.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatal(err)
	}
}

// montarChecklists: a pasta da Jandira espera o CPF; o laudo e o extrato dela, com o que falta dentro do laudo, estão no checklist de uma
// tarefa do Beto, e a tarefa mais antiga é a de um passo, sem cliente nem responsável.
func montarChecklists(t *testing.T) (m *mesaOperacao, reunir pgtype.UUID) {
	t.Helper()
	m = novaMesaOperacao(t)
	jandira := m.pasta(t, m.a, "Jandira Umbuzeiro", m.sessoes["ana"].UsuarioID, nil, false)
	m.itemBarema(t, m.a, jandira, "CPF", 1, "pendente")
	reunir = m.tarefaAberta(t, m.a, "Montar o pedido", m.sessoes["beto"].UsuarioID, jandira, nil, "pendente")
	m.checklist(t, reunir, "Documentos", "Laudo do ortopedista", "Extrato do FGTS", "Cópia do RG", "Senha do gov.br: abacate-123")
	m.mudar(t, `UPDATE checklist_itens SET feito_em = now() WHERE texto = 'Cópia do RG'`)
	m.mudar(t, `INSERT INTO checklist_itens (tenant_id, checklist_id, pai_id, texto, ordem)
		SELECT tenant_id, checklist_id, id, 'Assinatura do médico', 'a' FROM checklist_itens WHERE texto = 'Laudo do ortopedista'`)
	arquivo := m.tarefaAberta(t, m.a, "Arrumar o arquivo", nil, nil, nil, "pendente")
	m.checklist(t, arquivo, "Passos", "Comprar caixas")
	m.mudar(t, `UPDATE tarefas SET criada_em = $2::timestamptz - CASE WHEN id = $1 THEN interval '20 days' ELSE interval '30 days' END WHERE id = ANY($3)`,
		reunir, m.agora, []pgtype.UUID{reunir, arquivo})

	m.checklist(t, m.tarefaAberta(t, m.a, "Já concluída", nil, jandira, nil, "concluida"), "Documentos", "Laudo antigo")
	arquivada := m.tarefaAberta(t, m.a, "Arquivada", nil, jandira, nil, "pendente")
	m.checklist(t, arquivada, "Documentos", "Laudo arquivado")
	m.mudar(t, `UPDATE tarefas SET arquivada_em = now() WHERE id = $1`, arquivada)
	outro := m.sessoes["outro"].TenantID
	m.checklist(t, m.tarefaAberta(t, outro, "De outro escritório", nil, nil, nil, "pendente"), "Documentos", "Laudo alheio")
	return m, reunir
}

// Spec 116, item 21: o documento que falta também está no checklist da tarefa aberta, que todo papel vê, com a pasta ainda na frente.
func TestOperacao_DocumentosNosChecklists(t *testing.T) {
	m, reunir := montarChecklists(t)
	for _, quem := range []string{"admin", "ana", "beto"} {
		v := m.ver(t, quem, OperacaoDocumentos, "", "")
		if v.Partes[0].Nome != "pastas com documento faltando" || v.Partes[0].Total != 1 {
			t.Errorf("%s: primeira parte = %+v", quem, v.Partes[0])
		}
		p := v.parte(t, checklistsPorFazer)
		conferirNomes(t, quem, p.Itens, "Arrumar o arquivo", "Montar o pedido")
		quer := []string{"Documentos: Laudo do ortopedista, Assinatura do médico (Laudo do ortopedista), Extrato do FGTS, Senha do gov.br: [CREDENCIAL_REMOVIDA]"}
		if it := p.Itens[1]; !slices.Equal(it.Motivos, quer) || it.Cliente != "Jandira Umbuzeiro" || it.Responsavel != "Beto" || it.Tempo != "há 20 dias" ||
			it.Quando != "desde "+m.agora.AddDate(0, 0, -20).In(fusoSP).Format(formatoDia) || it.Link != "/tarefas?aberto="+reunir.String() {
			t.Errorf("%s: %+v", quem, it)
		}
		if it := p.Itens[0]; it.Cliente != "" || it.Responsavel != ninguemDefinido || !strings.Contains(p.Regra, "passo") {
			t.Errorf("%s: sem cliente = %+v, regra = %q", quem, it, p.Regra)
		}
	}
	// "laudo do ortopedista" tem 20 letras, o tamanho do número de processo
	for termo, quer := range map[string][]string{"jandira": {"Montar o pedido"}, "laudo do ortopedista": {"Montar o pedido"}, "caixas": {"Arrumar o arquivo"},
		"assinatura medico": {"Montar o pedido"}, "copia rg": {}, "laudo antigo": {}, "laudo arquivado": {}, "laudo alheio": {}, "abacate-123": {}} {
		conferirNomes(t, termo, m.ver(t, "ana", OperacaoDocumentos, "", termo).parte(t, checklistsPorFazer).Itens, quer...)
	}
	if p := m.ver(t, "ana", OperacaoDocumentos, "beto", "").parte(t, checklistsPorFazer); p.Total != 1 || p.SemResponsavel != 1 {
		t.Errorf("de Beto = %+v", p)
	}
	m.mudar(t, `UPDATE checklist_itens SET feito_em = now() WHERE tenant_id = $1`, m.a)
	m.mudar(t, `UPDATE itens_barema SET status = 'recebido' WHERE tenant_id = $1`, m.a)
	if v := m.ver(t, "ana", OperacaoDocumentos, "", ""); v.Vazio != "Nada pendente." || len(v.Partes) != 2 {
		t.Errorf("sem nada faltando = %+v", v)
	}
}

// O espaço privado segue a tela e o cliente travado é só da direção: para quem não vê, nem o item, nem a conta, nem o termo entregam.
func TestOperacao_DocumentosPrivadosETravados(t *testing.T) {
	m, _ := montarChecklists(t)
	travado := inserir(t, m.pool, `INSERT INTO clientes (tenant_id, nome, processamento_autorizado) VALUES ($1, 'Cliente Travado', false) RETURNING id`, m.a)
	m.checklist(t, m.tarefaAberta(t, m.a, "Do travado", m.sessoes["ana"].UsuarioID, travado, nil, "pendente"), "Documentos", "Certidão sigilosa")
	privada := m.tarefaAberta(t, m.a, "Dos sócios", m.sessoes["ana"].UsuarioID, nil, nil, "pendente")
	m.checklist(t, privada, "Documentos", "Contrato sigiloso")
	espaco := inserir(t, m.pool, `INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'Sócios', 'a', true) RETURNING id`, m.a)
	m.mudar(t, `WITH l AS (INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'Acordos', 'a') RETURNING id)
		UPDATE tarefas SET lista_id = (SELECT id FROM l) WHERE id = $3`, m.a, espaco, privada)
	m.sessoes["gestor"] = sessao.Identidade{TenantID: m.a, UsuarioID: m.sessoes["beto"].UsuarioID, Papel: sessao.Gestor}
	for quem, quer := range map[string]struct {
		total                         int
		certidao, contrato, daJandira int
	}{"ana": {2, 0, 0, 1}, "gestor": {3, 0, 1, 1}, "admin": {4, 1, 1, 1}} {
		if p := m.ver(t, quem, OperacaoDocumentos, "", "").parte(t, checklistsPorFazer); p.Total != quer.total || len(p.Itens) != quer.total {
			t.Errorf("%s = %+v, quero %d", quem, p, quer.total)
		}
		for termo, n := range map[string]int{"certidao sigilosa": quer.certidao, "cliente travado": quer.certidao, "contrato sigiloso": quer.contrato, "jandira": quer.daJandira} {
			if p := m.ver(t, quem, OperacaoDocumentos, "", termo).parte(t, checklistsPorFazer); p.Total != n {
				t.Errorf("%s, %q = %+v, quero %d", quem, termo, p, n)
			}
		}
	}
	m.mudar(t, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3)`, m.a, espaco, m.sessoes["ana"].UsuarioID)
	if p := m.ver(t, "ana", OperacaoDocumentos, "", "contrato sigiloso").parte(t, checklistsPorFazer); p.Total != 1 {
		t.Errorf("o membro do espaço = %+v", p)
	}
}

// A lista cortada continua até o fim, e a tarefa mais nova, fora do corte, aparece pelo termo.
func TestOperacao_DocumentosDosChecklistsEmPaginas(t *testing.T) {
	m := novaMesaOperacao(t)
	for i := range 65 {
		id := m.tarefaAberta(t, m.a, "Reunir documentos", nil, nil, nil, "pendente")
		m.checklist(t, id, "Documentos", fmt.Sprintf("Documento %02d", i), "RG", "CPF", "CTPS", "Laudo", "Extrato", "Foto")
		m.mudar(t, `UPDATE tarefas SET criada_em = $2 WHERE id = $1`, id, m.agora.AddDate(0, 0, -70+i/2)) // duas por dia
	}
	p := m.ver(t, "ana", OperacaoDocumentos, "", "").parte(t, checklistsPorFazer)
	if p.Total != 65 || len(p.Itens) != maxItensPorParte || p.ContinuaEm != maxItensPorParte+1 {
		t.Fatalf("primeira página = %+v", p)
	}
	if ms := p.Itens[0].Motivos; !slices.Equal(ms, []string{"Documentos: Documento 00, RG, CPF, CTPS, Laudo", "e mais 2 por fazer"}) {
		t.Errorf("motivos = %q", ms)
	}
	vistos := map[string]bool{}
	for de := 1; de > 0; {
		p = m.verPedido(t, "ana", PedidoDaOperacao{Assunto: OperacaoDocumentos, Parte: checklistsPorFazer, APartirDe: de}).parte(t, checklistsPorFazer)
		for _, it := range p.Itens {
			vistos[it.Link] = true
		}
		if p.ForaDaLista != 65-len(vistos) {
			t.Fatalf("a partir de %d: fora = %d, vistos = %d", de, p.ForaDaLista, len(vistos))
		}
		de = p.ContinuaEm
	}
	if len(vistos) != 65 {
		t.Errorf("vistos = %d", len(vistos))
	}
	if p = m.ver(t, "ana", OperacaoDocumentos, "", "documento 64").parte(t, checklistsPorFazer); p.Total != 1 || p.ForaDaLista != 0 {
		t.Errorf("a mais nova, pelo termo = %+v", p)
	}
}

// Spec 117: o vazio de um assunto diz em qual o termo está, também sem a palavra de ligação; sem nada em nenhum, não inventa lugar.
func TestOperacao_VazioDizOndeOTermoEsta(t *testing.T) {
	m, _ := montarChecklists(t)
	for _, assunto := range []string{OperacaoPendencias, OperacaoResponsavel, OperacaoPrazos} {
		v := m.ver(t, "ana", assunto, "", "laudo ortopedista")
		if !strings.Contains(v.ForaDaqui, "documentos ("+checklistsPorFazer+": 1)") || !v.Respondeu() {
			t.Errorf("%s: vazio %q, fora daqui %q", assunto, v.Vazio, v.ForaDaqui)
		}
	}
	if v := m.ver(t, "ana", OperacaoPendencias, "", "alheio"); v.ForaDaqui != "" || v.Vazio == "" || v.Respondeu() { // só existe no outro escritório
		t.Errorf("sem nada: %+v", v)
	}
}

// Spec 117: a carteira do atendente não traz a tarefa do colega, mas diz que ela existe e onde está; a de espaço privado não é contada.
func TestOperacao_DizATarefaDoColegaComOTermo(t *testing.T) {
	m := novaMesaOperacao(t)
	ana, beto := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	pasta := m.pasta(t, m.a, "Jandira Umbuzeiro", ana, nil, false)
	m.tarefaAberta(t, m.a, "Preparar a réplica", ana, pasta, nil, "pendente")
	m.tarefaAberta(t, m.a, "Buscar a matrícula", beto, pasta, nil, "pendente")
	privada := m.tarefaAberta(t, m.a, "Segredo da Jandira", ana, pasta, nil, "pendente")
	lista := inserir(t, m.pool, `WITH e AS (INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'Direção', 'zz', true) RETURNING id)
		INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Só da direção', 'a' FROM e RETURNING id`, m.a)
	m.mudar(t, `WITH s AS (INSERT INTO status_tarefa (tenant_id, espaco_id, nome, grupo, ordem) SELECT tenant_id, espaco_id, 'Aberta', 'nao_iniciado', 0 FROM listas WHERE id = $2 RETURNING id)
		UPDATE tarefas SET lista_id = $2, status_id = (SELECT id FROM s) WHERE id = $1`, privada, lista)
	v := m.ver(t, "beto", OperacaoCarteira, "", "Jandira")
	if v.parte(t, "tarefas abertas").Total != 1 || !strings.Contains(v.ForaDaqui, "há mais 1 em aberto") || strings.Contains(fmt.Sprintf("%+v", v), "Segredo") {
		t.Errorf("carteira do Beto: %+v", v)
	}
	for quem, pessoa := range map[string]string{"beto": "eu", "admin": ""} { // pediu só as suas, ou já vê todas
		if v := m.ver(t, quem, OperacaoCarteira, pessoa, "Jandira"); v.ForaDaqui != "" {
			t.Errorf("%s/%q: %q", quem, pessoa, v.ForaDaqui)
		}
	}
}
