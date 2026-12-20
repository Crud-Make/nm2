package equipe

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

func TestLaco_SomaUsoENomes(t *testing.T) {
	c := ia.Chamada{ID: "1", Nome: "x", Entrada: json.RawMessage(`{}`)}
	p1, p2 := iateste.Chamadas(c, c), iateste.Texto("fim")
	p1.Resposta.Uso, p2.Resposta.Uso = ia.Uso{Entrada: 10, Saida: 2, CustoCentavos: 1}, ia.Uso{Entrada: 5, CacheLida: 5, Saida: 1}
	chamadas := 0
	texto, uso, nomes, err := Laco(t.Context(), iateste.Novo(p1, p2), ia.Pedido{Ferramentas: []ia.Ferramenta{{Nome: "x", Nivel: 1}}}, func(context.Context, ia.Chamada) ia.Resultado {
		chamadas++
		return ia.Resultado{Conteudo: "{}"}
	}, MaxPassos)
	if err != nil || texto != "fim" || uso.Entrada != 20 || uso.Saida != 3 || len(nomes) != 1 || chamadas != 2 {
		t.Errorf("texto = %q, uso = %+v, nomes = %v, chamadas = %d, err = %v", texto, uso, nomes, chamadas, err)
	}
}

func TestLaco_PassosAcabam(t *testing.T) {
	c := ia.Chamada{ID: "1", Nome: "x"}
	_, _, _, err := Laco(t.Context(), iateste.Novo(iateste.Chamadas(c), iateste.Chamadas(c)), ia.Pedido{},
		func(context.Context, ia.Chamada) ia.Resultado { return ia.Resultado{} }, 2)
	if !errors.Is(err, ErrSemResposta) {
		t.Errorf("err = %v", err)
	}
}

// O nome vem do modelo: fora das ferramentas dadas, a auditoria e o log só veem Desconhecida.
func TestLaco_NomeForaDasFerramentas(t *testing.T) {
	c := ia.Chamada{ID: "1", Nome: "o cliente Fulano deve 300 reais"}
	_, _, nomes, err := Laco(t.Context(), iateste.Novo(iateste.Chamadas(c), iateste.Texto("fim")),
		ia.Pedido{Ferramentas: []ia.Ferramenta{{Nome: "x", Nivel: 1}}}, func(context.Context, ia.Chamada) ia.Resultado { return ia.Resultado{} }, 2)
	if err != nil || len(nomes) != 1 || nomes[0] != Desconhecida {
		t.Errorf("nomes = %q, err = %v", nomes, err)
	}
}
