package painel

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/audiencia"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

func idN(n byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{15: n}, Valid: true} }

func sp(dia, hora int) time.Time { return time.Date(2026, 10, dia, hora, 0, 0, 0, fusoSP) }

// Spec 110, risco de cliente sem resposta: a mesma hora do próximo dia útil; 12/10 é feriado nacional (segunda).
func TestLimiteDaResposta(t *testing.T) {
	for _, c := range []struct {
		nome            string
		desde, esperado time.Time
	}{
		{"terça", sp(6, 15), sp(7, 15)},
		{"sexta antes do feriado de segunda", sp(9, 10), sp(13, 10)},
		{"sábado conta do começo da terça", sp(10, 20), sp(14, 0)},
	} {
		if got := limiteDaResposta(c.desde); !got.Equal(c.esperado) {
			t.Errorf("%s: limite = %s, esperado %s", c.nome, got, c.esperado)
		}
	}
}

func TestRiscoSemResposta(t *testing.T) {
	es := []conversa.Espera{{ConversaID: idN(1), Quando: sp(6, 15)}, {ConversaID: idN(2), Quando: sp(6, 17)},
		{ConversaID: idN(3), Quando: sp(5, 9), Bloqueado: true}}
	got := riscoSemResposta(es, sp(7, 16))
	if len(got) != 1 || got[0].Link != "/caixa?aba=todas&conversa="+idN(1).String() || got[0].Tempo != "há 25 h" {
		t.Errorf("sem resposta = %+v", got)
	}
}

func TestRiscoCarga(t *testing.T) {
	carga := func(ns ...int) (ts []tarefa.Aberta, equipe []usuario.Pessoa) {
		for i, n := range ns {
			id := idN(byte(i + 1))
			equipe = append(equipe, usuario.Pessoa{ID: id, Nome: string(rune('A' + i))})
			for range n {
				ts = append(ts, tarefa.Aberta{Responsaveis: []pgtype.UUID{id}})
			}
		}
		return ts, equipe
	}
	for _, c := range []struct {
		nome     string
		ns       []int
		esperado int
	}{
		{"dobro da média das outras", []int{10, 5, 5}, 1}, {"quase o dobro", []int{10, 5, 6}, 0},
		{"abaixo do mínimo", []int{9, 0, 0}, 0}, {"as outras sem nada", []int{10, 0}, 1},
		{"só uma pessoa", []int{40}, 0}, {"todos cheios", []int{30, 30}, 0},
	} {
		ts, equipe := carga(c.ns...)
		if got := riscoCarga(ts, equipe); len(got) != c.esperado {
			t.Errorf("%s: riscos = %+v", c.nome, got)
		}
	}
	ts, equipe := carga(12, 3, 2)
	if got := riscoCarga(ts, equipe)[0].Motivos[0]; got != "12 tarefas abertas; a média das outras 2 pessoas é 2,5" {
		t.Errorf("motivo = %q", got)
	}
}

func TestRiscosDePrazo(t *testing.T) {
	agora, hoje := sp(14, 12), sp(14, 0)
	dia := func(d int) time.Time { return time.Date(2026, 10, d, 0, 0, 0, 0, time.UTC) }
	ontem, amanha := sp(13, 18), sp(15, 18)
	ana := []pgtype.UUID{idN(9)}
	ps := []processo.PrazoAte{{ProcessoID: idN(1), Numero: "um", DataLimite: dia(13)}, {ProcessoID: idN(2), Numero: "dois", DataLimite: dia(15)},
		{ProcessoID: idN(3), Numero: "três", DataLimite: dia(14)}}
	donos := map[pgtype.UUID][]pgtype.UUID{idN(3): ana}
	ts := []tarefa.Aberta{{Descricao: "vencida sem ninguém", Prazo: &ontem, Fatal: true}, {Descricao: "amanhã com dono", Prazo: &amanha, Fatal: true, Responsaveis: ana},
		{Descricao: "vencida com dono", Prazo: &ontem, Fatal: true, Responsaveis: ana}, {Descricao: "sem prazo"}}
	for _, c := range []struct {
		nome     string
		itens    []ItemOperacao
		esperado []string
	}{
		{"sem responsável", riscoPrazoSemResponsavel(ps, donos, ts, agora, hoje), []string{"um", "dois", "vencida sem ninguém"}},
		{"vencido", riscoPrazoVencido(ps, donos, ts, agora, hoje), []string{"um", "vencida sem ninguém", "vencida com dono"}},
	} {
		conferirNomes(t, c.nome, c.itens, c.esperado...)
	}
}

func TestRiscoParadoESemDocumento(t *testing.T) {
	parado := func(n byte, dias int, situacao string) processo.Processo {
		return processo.Processo{ID: idN(n), NumeroCNJ: string(rune('a' + n)), DiasParado: dias, Situacao: situacao}
	}
	got := riscoParado([]processo.Processo{parado(0, 30, processo.Ativo), parado(1, 29, processo.Ativo), parado(2, 90, "suspenso")}, nil, sp(14, 0))
	if len(got) != 1 || got[0].Link != "/processos?aberto="+idN(0).String() || got[0].Tempo != "há 30 dias" {
		t.Errorf("parado = %+v", got)
	}
	as := []audiencia.Audiencia{{ID: "1", DataHora: sp(16, 9)}, {ID: "2", DataHora: sp(16, 9)}}
	as[0].Cliente.ID, as[0].Cliente.Nome = idN(5).String(), "Com falta"
	as[1].Cliente.ID, as[1].Cliente.Nome = idN(6).String(), "Completa"
	conferirNomes(t, "sem documento", riscoSemDocumento(as, []controladoria.DocumentoFaltando{{ClienteID: idN(5), Rotulos: []string{"RG"}},
		{ClienteID: idN(7), Rotulos: []string{"CPF"}}}, nil), "Audiência de Com falta")
}

func conferirNomes(t *testing.T, caso string, itens []ItemOperacao, esperado ...string) {
	t.Helper()
	nomes := make([]string, len(itens))
	for i, it := range itens {
		nomes[i] = it.Nome
	}
	if !slices.Equal(nomes, esperado) {
		t.Errorf("%s: %q, esperado %q", caso, nomes, esperado)
	}
}

func (p ParteDaOperacao) motivo(nome string) int {
	for _, m := range p.PorMotivo {
		if m.Nome == nome {
			return m.Total
		}
	}
	return 0
}

// Espaço privado conta e não mostra o título a quem não tem acesso; sem nada, diz que não há; sem ler quem responde, não acusa falta.
func TestOperacao_CarteiraPrivadaVaziaESemDonos(t *testing.T) {
	p, m := novaMesaPrivada(t), novaMesaOperacao(t)
	for _, quem := range []string{"admin", "outro"} {
		if v := m.ver(t, quem, OperacaoCarteira, "", ""); v.Vazio != "Nenhuma pasta, processo ativo nem tarefa aberta nesta visão." || len(v.Partes) != 3 {
			t.Errorf("escritório vazio = %+v", v)
		}
	}
	m.mesaLembretes, m.a = p.mesaLembretes, p.sessoes["admin"].TenantID
	for quem, titulo := range map[string]string{"responsavel": tarefa.TituloOculto, "membro": "SIGILO-TITULO"} {
		ts := m.ver(t, quem, OperacaoCarteira, "", "").parte(t, "tarefas abertas")
		if ts.Total != 3 || !slices.ContainsFunc(ts.Itens, func(it ItemOperacao) bool { return it.Nome == titulo }) ||
			(quem == "responsavel" && slices.ContainsFunc(ts.Itens, func(it ItemOperacao) bool { return strings.Contains(it.Nome+it.Cliente, "SIGILO") })) {
			t.Errorf("%s = %+v", quem, ts)
		}
	}
	if it := naCarteira(&leituraDaOperacao{semDonos: true}, ItemOperacao{}); it.peso != 1 || !slices.Equal(it.Motivos, []string{"responsável não lido"}) {
		t.Errorf("sem ler quem responde = %+v", it)
	}
}
