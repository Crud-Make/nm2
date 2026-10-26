package agente

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// baseFalsa é o módulo conhecimento na fronteira.
type baseFalsa struct {
	tem      bool
	trechos  []Trecho
	erro     error
	tenant   pgtype.UUID
	pergunta string
}

func (b *baseFalsa) TemFontes(_ context.Context, tenant pgtype.UUID, _ string) (bool, error) {
	b.tenant = tenant
	return b.tem, nil
}

func (b *baseFalsa) Buscar(_ context.Context, _ pgtype.UUID, _, pergunta string, _ int) ([]Trecho, error) {
	b.pergunta = pergunta
	return b.trechos, b.erro
}

func temFerramenta(p ia.Pedido, nome string) bool {
	for _, f := range p.Ferramentas {
		if f.Nome == nome {
			return true
		}
	}
	return false
}

// rodarConsulta: o modelo consulta, depois responde; devolve o que o modelo recebeu da consulta.
func rodarConsulta(t *testing.T, base *baseFalsa) (ia.Pedido, string) {
	t.Helper()
	consulta := ia.Chamada{ID: "1", Nome: ferramentaConhecimento, Entrada: json.RawMessage(`{"pergunta":"que documentos levo?"}`)}
	resposta := ia.Chamada{ID: "2", Nome: ferramentaResponder, Entrada: json.RawMessage(`{"texto":"Vou confirmar e te aviso."}`)}
	c := novoCenario(t, iateste.Chamadas(consulta), iateste.Chamadas(resposta), iateste.Texto(""))
	c.turno.Conhecimento = base
	conv := c.receber(t, "5511900000040", "que documentos levo?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatalf("turno: %v", err)
	}
	if base.tenant != c.tenant {
		t.Errorf("TemFontes com tenant %v, quero %v", base.tenant, c.tenant)
	}
	pedidos := c.modelo.Pedidos()
	if len(pedidos) < 2 {
		t.Fatalf("pedidos = %d", len(pedidos))
	}
	ultima := pedidos[1].Mensagens[len(pedidos[1].Mensagens)-1]
	if len(ultima.Resultados) != 1 {
		t.Fatalf("resultados = %+v", ultima.Resultados)
	}
	return pedidos[0], ultima.Resultados[0].Conteudo
}

// Spec 022, cenário 12: sem material a ferramenta não aparece.
func TestTurno_SemMaterialSemConsulta(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(ia.Chamada{ID: "1", Nome: ferramentaResponder,
		Entrada: json.RawMessage(`{"texto":"Oi"}`)}), iateste.Texto(""))
	c.turno.Conhecimento = &baseFalsa{}
	conv := c.receber(t, "5511900000041", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	p := c.modelo.Pedidos()[0]
	if temFerramenta(p, ferramentaConhecimento) || len(p.Ferramentas) != len(ferramentas) {
		t.Errorf("ferramentas = %d, sem material a lista não muda", len(p.Ferramentas))
	}
}

// Cenários 12, 13 e 15: com material a ferramenta aparece e o modelo recebe texto, nota e fonte, sem id.
func TestTurno_ConsultaLevaTrechosSemID(t *testing.T) {
	base := &baseFalsa{tem: true, trechos: []Trecho{{Conteudo: "RG e CPF", Nota: 0.82, Fonte: "Checklist.pdf"}}}
	p, conteudo := rodarConsulta(t, base)
	if !temFerramenta(p, ferramentaConhecimento) {
		t.Fatal("com material, a ferramenta precisa estar no turno")
	}
	if base.pergunta != "que documentos levo?" {
		t.Errorf("pergunta = %q", base.pergunta)
	}
	var lidos []map[string]any
	if err := json.Unmarshal([]byte(conteudo), &lidos); err != nil || len(lidos) != 1 {
		t.Fatalf("conteúdo = %s (%v)", conteudo, err)
	}
	for k := range lidos[0] {
		if k != "conteudo" && k != "nota" && k != "fonte" {
			t.Errorf("campo %q não vai ao modelo", k)
		}
	}
}

// Cenário 16: falha ou sem chave vira orientação ao modelo e o turno segue.
func TestTurno_ConsultaFalhaOrientaOModelo(t *testing.T) {
	_, conteudo := rodarConsulta(t, &baseFalsa{tem: true, erro: errors.New("sem chave")})
	if !strings.Contains(conteudo, "não invente fatos") {
		t.Errorf("conteúdo = %q", conteudo)
	}
}
