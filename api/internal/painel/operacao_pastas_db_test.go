package painel

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
)

// pendenciaDe abre uma pendência com tantos dias.
func (m *mesaOperacao) pendenciaDe(t *testing.T, tenant, pasta pgtype.UUID, tipo, texto string, dias int, resolvida bool) {
	t.Helper()
	id := m.pendencia(t, tenant, pasta, tipo, texto, resolvida)
	inserir(t, m.pool, `UPDATE pendencias_cliente SET criado_em = $2 WHERE id = $1 RETURNING id`, id, m.agora.AddDate(0, 0, -dias))
}

// tela lê uma rota de outro módulo com a sessão de quem pergunta, para comparar o número.
func (m *mesaOperacao) tela(t *testing.T, quem, caminho string, destino any) {
	t.Helper()
	m.h = servidor.New(m.pool, "teste", append(controladoria.RotasPasta077(m.sessoes, m.pool, nil, nil), audiencia.Rotas(m.sessoes, m.pool)...)...)
	rec := m.pedir(t, quem, http.MethodGet, caminho, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: %d %s", caminho, rec.Code, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), destino); err != nil {
		t.Fatal(err)
	}
}

// Spec 115, itens 13 e 15: as abertas da mais antiga para a mais nova, com o total da tela, para todo papel.
func TestOperacao_Pendencias(t *testing.T) {
	m := novaMesaOperacao(t)
	outro := m.sessoes["outro"].TenantID
	maria := m.pasta(t, m.a, "Maria", m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID, false)
	joana := m.pasta(t, m.a, "Joana", nil, nil, false)
	for i := range 33 {
		m.pendenciaDe(t, m.a, maria, "divergencia", fmt.Sprintf("Pendência %02d", i), i+1, false)
	}
	m.pendenciaDe(t, m.a, joana, "sem_processo", "Falta achar o processo", 90, false)
	m.pendenciaDe(t, m.a, maria, "outro", "já resolvida", 200, true)
	m.pendenciaDe(t, m.a, m.pasta(t, m.a, "Arquivada", nil, nil, true), "outro", "da arquivada", 300, false)
	m.pendenciaDe(t, outro, m.pasta(t, outro, "Do B", nil, nil, false), "outro", "do outro escritório", 400, false)

	naTela := 0
	for _, pasta := range []pgtype.UUID{maria, joana} {
		var l struct{ Itens []controladoria.Pendencia }
		m.tela(t, "ana", "/v1/clientes/"+pasta.String()+"/pendencias", &l)
		for _, p := range l.Itens {
			if p.ResolvidaEm == "" {
				naTela++
			}
		}
	}
	for _, quem := range []string{"ana", "admin"} {
		p := m.ver(t, quem, OperacaoPendencias, "", "").parte(t, "pendências das pastas")
		if p.Total != naTela || p.Total != 34 || len(p.Itens) != maxItensOperacao || p.ForaDaLista != 4 {
			t.Fatalf("%s: total = %d, tela = %d, itens = %d, fora = %d", quem, p.Total, naTela, len(p.Itens), p.ForaDaLista)
		}
		if it := p.Itens[0]; it.Nome != "Falta achar o processo" || it.Cliente != "Joana" || it.Motivos[0] != "Sem processo" ||
			it.Quando != "desde "+m.agora.AddDate(0, 0, -90).Format(formatoDia) || it.Tempo != "há 90 dias" ||
			it.Responsavel != ninguemDefinido || it.Link != "/controladoria/"+joana.String()+"?aba=pendencias" {
			t.Errorf("%s: a mais antiga = %+v", quem, it)
		}
		if a, b := p.Itens[1], p.Itens[29]; a.Nome != "Pendência 32" || a.Responsavel != "Ana, Beto" || b.Nome != "Pendência 04" {
			t.Errorf("%s: ordem = %q (%s) até %q", quem, a.Nome, a.Responsavel, b.Nome)
		}
	}
	if p := m.ver(t, "beto", OperacaoPendencias, "ana", "").parte(t, "pendências das pastas"); p.Total != 33 || p.SemResponsavel != 1 {
		t.Errorf("de Ana: total = %d, sem responsável = %d", p.Total, p.SemResponsavel)
	}
	if p := m.ver(t, "admin", OperacaoPendencias, "eu", "").parte(t, "pendências das pastas"); p.Total != 0 || p.SemResponsavel != 1 {
		t.Errorf("de quem não tem pasta: %+v", p)
	}
}

// Spec 115, item 14: cada pasta uma vez, com o que falta, da falta mais antiga para a mais nova.
func TestOperacao_Documentos(t *testing.T) {
	m := novaMesaOperacao(t)
	outro := m.sessoes["outro"].TenantID
	pasta := func(tenant pgtype.UUID, nome string, advogado any, arquivada bool, dias int, status string, rotulos ...string) pgtype.UUID {
		id := m.pasta(t, tenant, nome, advogado, nil, arquivada)
		for i, r := range rotulos {
			m.itemBarema(t, tenant, id, r, i+1, status)
		}
		if _, err := m.pool.Exec(t.Context(), `UPDATE itens_barema SET criado_em = $2 WHERE cliente_id = $1`, id, m.agora.AddDate(0, 0, -dias)); err != nil {
			t.Fatal(err)
		}
		return id
	}
	pasta(m.a, "Nova", m.sessoes["ana"].UsuarioID, false, 3, "pendente", "Contrato")
	velha := pasta(m.a, "Velha", nil, false, 60, "pendente", "RG", "CPF")
	pasta(m.a, "Completa", nil, false, 90, "recebido", "RG")
	pasta(m.a, "Arquivada", nil, true, 90, "pendente", "RG")
	pasta(outro, "Do B", nil, false, 90, "pendente", "RG")
	p := m.ver(t, "beto", OperacaoDocumentos, "", "").parte(t, "pastas com documento faltando")
	conferirNomes(t, "documentos", p.Itens, "Faltam RG, CPF", "Faltam Contrato")
	if it := p.Itens[0]; p.Total != 2 || it.Cliente != "Velha" || it.Tempo != "há 60 dias" || it.Responsavel != ninguemDefinido ||
		it.Link != "/controladoria/"+velha.String()+"?aba=barema" {
		t.Errorf("documentos = %+v", p)
	}
	if p = m.ver(t, "beto", OperacaoDocumentos, "ana", "").parte(t, "pastas com documento faltando"); p.Total != 1 || p.SemResponsavel != 1 {
		t.Errorf("de Ana = %+v", p)
	}
}

// Spec 115, item 14: todas as próximas, também depois dos 7 dias, com o total do filtro da tela.
func TestOperacao_Audiencias(t *testing.T) {
	m := novaMesaOperacao(t)
	m.agora = time.Now() // o filtro da tela usa o relógio do banco
	if v := m.ver(t, "ana", OperacaoAudiencias, "", ""); v.Vazio != "Nenhuma audiência agendada de agora em diante." {
		t.Errorf("sem audiência = %+v", v)
	}
	ana := m.sessoes["ana"].UsuarioID
	pasta := m.pasta(t, m.a, "Maria", nil, nil, false)
	proc := m.processo(t, m.a, "11111111120268260100", nil, 1, nil)
	for _, dias := range []int{400, 40, 2, -1} {
		m.audiencia(t, pasta, proc, m.agora.AddDate(0, 0, dias), ana)
	}
	m.audiencia(t, pasta, proc, m.agora.AddDate(0, 0, 1), nil)
	inserir(t, m.pool, `UPDATE audiencias SET status = 'cancelada' WHERE tenant_id = $1 AND data_hora = $2 RETURNING id`, m.a, m.agora.AddDate(0, 0, 40))
	var naTela audiencia.Pagina
	m.tela(t, "ana", "/v1/audiencias?proximas=true", &naTela)
	v := m.ver(t, "ana", OperacaoAudiencias, "", "")
	p := v.parte(t, "próximas audiências")
	if p.Total != 3 || int64(p.Total) != naTela.Total || p.Incompleta || v.Vazio != "" {
		t.Fatalf("tela = %d, audiências = %+v", naTela.Total, v)
	}
	for i, dias := range []int{1, 2, 400} {
		if it := p.Itens[i]; it.Quando != m.agora.AddDate(0, 0, dias).In(fusoSP).Format(formatoHora) || it.Link != "/audiencias/"+naTela.Itens[i].ID {
			t.Errorf("%dª = %+v", i+1, it)
		}
	}
	if p = m.ver(t, "beto", OperacaoAudiencias, "ana", "").parte(t, "próximas audiências"); p.Total != 2 || p.SemResponsavel != 1 {
		t.Errorf("de Ana = %+v", p)
	}
	if v = m.ver(t, "outro", OperacaoAudiencias, "", ""); v.Vazio == "" {
		t.Errorf("outro escritório = %+v", v)
	}
}
