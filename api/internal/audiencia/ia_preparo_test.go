package audiencia

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Spec 055, parte B, sem banco: modo inválido não chama a IA; a blindagem e o contexto seguem o NM ONE.

func TestPrepararModoInvalidoNaoChamaIA(t *testing.T) {
	_, err := Preparar(t.Context(), nil, &processo.Assistente{}, pgtype.UUID{}, pgtype.UUID{}, PedidoDePreparo{Modo: "parecer"}, time.Now())
	if !errors.Is(err, errModoInvalido) {
		t.Fatalf("erro %v", err)
	}
}

func TestNormalizarPreparo(t *testing.T) {
	blocos := []Bloco{{Titulo: "vazio"}, {Titulo: "a", Itens: []string{"1"}}, {Titulo: "b", Itens: []string{"1"}},
		{Titulo: "c", Itens: []string{"1"}}, {Titulo: "d", Itens: []string{"1"}}, {Titulo: "e", Itens: []string{"1"}}}
	p := normalizarPreparo(Preparo{Modo: "outro", Blocos: blocos}, ModoPerguntas, time.Now())
	if len(p.Blocos) != maxBlocosPreparo || p.Blocos[0].Titulo != "a" || p.Modo != ModoPerguntas || p.Paragrafos == nil {
		t.Errorf("preparo %+v", p)
	}
}

func TestContextoDoPreparoSemProcessoESemDadoPessoalDaTestemunha(t *testing.T) {
	hoje := time.Date(2026, 11, 5, 9, 0, 0, 0, time.UTC)
	d := Detalhe{Audiencia: Audiencia{Tipo: "instrucao_julgamento", DataHora: hoje.Add(72 * time.Hour), Status: "agendada", Link: "https://x"}}
	ts := []Testemunha{{Nome: "Maria", Cpf: "12345678900", Telefone: "71999990000", Status: "confirmada"}}
	c := contextoDoPreparo(d, nil, ts, hoje)
	for _, quer := range []string{"não está vinculada a um processo", "faltam 3 dia(s)", "(audiência por vídeo)", "- Maria |", "Nenhum item de preparação"} {
		if !strings.Contains(c, quer) {
			t.Errorf("contexto sem %q:\n%s", quer, c)
		}
	}
	if strings.Contains(c, "12345678900") || strings.Contains(c, "71999990000") {
		t.Error("CPF ou telefone da testemunha foi para a IA")
	}
}

// Spec 079, cenários 9 a 12: texto colado e comando, recusados antes da IA quando fora do limite.
func TestPedidoDePreparoValida(t *testing.T) {
	casos := []struct {
		p    PedidoDePreparo
		quer error
	}{
		{PedidoDePreparo{Modo: ModoLivre}, errSemComando},
		{PedidoDePreparo{Modo: ModoLivre, Comando: "  ok "}, errSemComando},
		{PedidoDePreparo{Modo: ModoLivre, Comando: "Faça a contestação oral"}, nil},
		{PedidoDePreparo{Modo: ModoResumo, TextoDoProcesso: strings.Repeat("á", maxTextoProcesso)}, nil},
		{PedidoDePreparo{Modo: ModoResumo, TextoDoProcesso: strings.Repeat("a", maxTextoProcesso+1)}, errTextoLongo},
		{PedidoDePreparo{Modo: ModoPerguntas, Comando: strings.Repeat("a", maxComando+1)}, errComandoLong},
	}
	for _, c := range casos {
		if err := c.p.validar(); !errors.Is(err, c.quer) {
			t.Errorf("%+v: erro %v, quero %v", c.p.Modo, err, c.quer)
		}
	}
}

func TestPedidoDePreparoInstrucaoEComplemento(t *testing.T) {
	p := PedidoDePreparo{Modo: ModoLivre, TextoDoProcesso: "Reclamante pede horas extras", Comando: "Liste os pontos fracos"}
	c := p.complemento()
	for _, quer := range []string{"TRECHO DO PROCESSO ENVIADO PELA EQUIPE", "material de consulta", "Reclamante pede horas extras", "PEDIDO DA EQUIPE\nListe os pontos fracos"} {
		if !strings.Contains(c, quer) {
			t.Errorf("complemento sem %q:\n%s", quer, c)
		}
	}
	if p.instrucao() != instrucaoDoComando || (PedidoDePreparo{Modo: ModoPerguntas}).instrucao() != instrucaoPerguntas {
		t.Error("instrução errada para o modo")
	}
	if (PedidoDePreparo{Modo: ModoResumo}).complemento() != "" {
		t.Error("sem texto e sem comando o contexto não muda")
	}
}
