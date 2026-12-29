package equipe

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// rodarComPortao roda uma chamada da ferramenta f pelo Laco e devolve se o dono rodou e o que ficou registrado.
func rodarComPortao(t *testing.T, pt *Portao, f ia.Ferramenta) (bool, []Registro) {
	t.Helper()
	var regs []Registro
	ctx := ComRegistro(ComPortao(t.Context(), pt), func(_ context.Context, r Registro) { regs = append(regs, r) })
	c := ia.Chamada{ID: "1", Nome: f.Nome, Entrada: json.RawMessage(`{"a":1}`)}
	rodou := false
	_, _, _, err := Laco(ctx, iateste.Novo(iateste.Chamadas(c), iateste.Texto("fim")), ia.Pedido{Ferramentas: []ia.Ferramenta{f}},
		func(context.Context, ia.Chamada) ia.Resultado { rodou = true; return ia.Resultado{} }, 2)
	if err != nil {
		t.Fatal(err)
	}
	return rodou, regs
}

// Nível 3 com teto 2: o dono não roda e a chamada vira proposta (cartão) com o roteiro.
func TestPortao_Nivel3ViraCartao(t *testing.T) {
	pt := &Portao{Dominio: "controladoria", Teto: TetoPadrao}
	rodou, _ := rodarComPortao(t, pt, ia.Ferramenta{Nome: "criar_pasta", Nivel: NivelExecutivo, Descricao: "Cria a pasta"})
	if rodou || pt.Proposta == nil || pt.Proposta.Tipo != "controladoria"+SepNivel+"criar_pasta" {
		t.Fatalf("rodou = %v, proposta = %+v", rodou, pt.Proposta)
	}
}

// Acima do teto e fora de 3/4 (aqui teto 1 e nível 2, ou sem nível): negada nivel_bloqueado; o portão não olha papel,
// então o admin também é recusado.
func TestPortao_AcimaDoTetoNegadoAteParaAdmin(t *testing.T) {
	for _, f := range []ia.Ferramenta{{Nome: "propor_nota", Nivel: NivelAssistente}, {Nome: "sem_nivel"}} {
		pt := &Portao{Dominio: "atendimento", Teto: NivelConsultivo}
		rodou, regs := rodarComPortao(t, pt, f)
		if rodou || pt.Proposta != nil || len(regs) != 1 || regs[0].Resultado != "negada" {
			t.Errorf("%s: rodou = %v, proposta = %+v, registros = %+v", f.Nome, rodou, pt.Proposta, regs)
		}
	}
}

// Suspenso: nem leitura roda.
func TestPortao_SuspensoRecusaTudo(t *testing.T) {
	rodou, _ := rodarComPortao(t, &Portao{Teto: TetoPadrao, Suspenso: true}, ia.Ferramenta{Nome: "ler", Nivel: NivelConsultivo})
	if rodou {
		t.Fatal("rodou com o Caco suspenso")
	}
}

// Liberada (o aceite do cartão) passa só a ferramenta do cartão.
func TestPortao_LiberadaPassa(t *testing.T) {
	rodou, _ := rodarComPortao(t, &Portao{Teto: TetoPadrao, Liberada: "criar_pasta"}, ia.Ferramenta{Nome: "criar_pasta", Nivel: NivelExecutivo})
	if !rodou {
		t.Fatal("a ferramenta liberada no aceite não rodou")
	}
}

// O resumo corta por campo inteiro, nunca no meio de um valor, e cabe na coluna.
func TestResumoCortaPorCampo(t *testing.T) {
	longo := strings.Repeat("a", 1990)
	r := resumoDe(ia.Ferramenta{Descricao: "Cria"}, json.RawMessage(`{"nome":"João","texto":"`+longo+`"}`))
	if utf8.RuneCountInString(r) > MaxResumo || !strings.HasPrefix(r, `Cria: nome: "João"`) || strings.Contains(r, "aaa") {
		t.Fatalf("resumo = %.80q (%d)", r, utf8.RuneCountInString(r))
	}
}

// Spec 107, item 5: no pedido que leu a internet, nada grava sem o cartão, nem com o tenant liberado até o nível 4.
func TestPortao_PedidoComInternetSoPropoe(t *testing.T) {
	for _, c := range []struct {
		nome            string
		nivel, teto     int
		roda, comCartao bool
	}{
		{"ver_processo", NivelConsultivo, NivelAutonomo, true, false},
		{"propor_nota", NivelAssistente, TetoPadrao, true, false},
		{"redigir_documento", NivelAssistente, TetoPadrao, false, true},
		{"criar_pasta", NivelExecutivo, NivelAutonomo, false, true},
		{"propor_ajuste_do_manual", NivelAutonomo, NivelAutonomo, false, true},
		{"redigir_documento", NivelAssistente, NivelConsultivo, false, false},
		{"sem_nivel", 0, NivelAutonomo, false, false},
	} {
		pt := &Portao{Dominio: "processos", Teto: c.teto, SoPropoe: true}
		rodou, _ := rodarComPortao(t, pt, ia.Ferramenta{Nome: c.nome, Nivel: c.nivel})
		if rodou != c.roda || (pt.Proposta != nil) != c.comCartao {
			t.Errorf("%s com teto %d: rodou = %v, cartão = %v", c.nome, c.teto, rodou, pt.Proposta != nil)
		}
	}
}
