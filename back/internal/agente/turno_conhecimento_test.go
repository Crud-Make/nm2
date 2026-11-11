package agente

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// baseFalsa é o módulo conhecimento na fronteira.
type baseFalsa struct {
	tem      bool
	trechos  []Trecho
	erro     error
	tenant   pgtype.UUID
	pergunta string
	ensaio   bool
}

func (b *baseFalsa) TemFontes(_ context.Context, tenant pgtype.UUID, _ string) (bool, error) {
	b.tenant = tenant
	return b.tem, nil
}

func (b *baseFalsa) Buscar(_ context.Context, _ pgtype.UUID, _, pergunta string, _ int, ensaio bool) ([]Trecho, error) {
	b.pergunta, b.ensaio = pergunta, ensaio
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
	// Spec 027, cenário 1: sem material, a regra de usá-lo não aparece.
	if strings.Contains(p.Estavel, instrucoesMaterial) || !strings.HasPrefix(p.Estavel, InstrucoesPlataforma) {
		t.Errorf("sem material, as regras da plataforma não mudam: %q", p.Estavel)
	}
}

// Cenários 12, 13 e 15: com material a ferramenta aparece e o modelo recebe texto, nota e fonte, sem id.
func TestTurno_ConsultaLevaTrechosSemID(t *testing.T) {
	base := &baseFalsa{tem: true, trechos: []Trecho{{Conteudo: "RG e CPF", Nota: 0.82, Fonte: "Checklist.pdf"}}}
	p, conteudo := rodarConsulta(t, base)
	if !temFerramenta(p, ferramentaConhecimento) {
		t.Fatal("com material, a ferramenta precisa estar no turno")
	}
	// Spec 027, cenário 1: com material, a regra permite afirmar o que veio dele e manda consultar antes.
	if !strings.HasPrefix(p.Estavel, InstrucoesPlataforma+instrucoesMaterial) ||
		!strings.Contains(instrucoesMaterial, "áreas de atuação, documentos e valores") {
		t.Errorf("com material, falta a regra de usá-lo nas regras da plataforma: %q", p.Estavel)
	}
	if base.ensaio {
		t.Error("o turno de verdade não é ensaio: a consulta precisa ser gravada")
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

// Spec 027, cenário 2: o veto de promessa recebe os trechos consultados no turno.
func TestTurno_VetoVeOsTrechosConsultados(t *testing.T) {
	consulta := ia.Chamada{ID: "1", Nome: ferramentaConhecimento, Entrada: json.RawMessage(`{"pergunta":"quanto custa?"}`)}
	resposta := ia.Chamada{ID: "2", Nome: ferramentaResponder, Entrada: json.RawMessage(`{"texto":"A consulta custa R$ 300."}`)}
	c := novoCenario(t, iateste.Chamadas(consulta), iateste.Chamadas(resposta), iateste.Texto(""))
	c.turno.Conhecimento = &baseFalsa{tem: true, trechos: []Trecho{{Conteudo: "Consulta inicial: R$ 300", Nota: 0.9, Fonte: "Tabela"}}}
	vetos := iateste.Novo(iateste.Texto(semVeto))
	c.turno.vetos = NewVetos(vetos)
	if err := c.rodar(t, c.receber(t, "5511900000042", "quanto custa?"), 1); err != nil {
		t.Fatal(err)
	}
	pedidos := vetos.Pedidos()
	if len(pedidos) != 1 || !strings.Contains(pedidos[0].Mensagens[0].Texto, "Consulta inicial: R$ 300") {
		t.Fatalf("o classificador não recebeu o trecho consultado: %+v", pedidos)
	}
}

// Spec 027, cenário 9: a consulta do Testar vai marcada como ensaio, para a base não gravar nem emitir o evento.
func TestTestar_ConsultaVaiComoEnsaio(t *testing.T) {
	consulta := ia.Chamada{ID: "1", Nome: ferramentaConhecimento, Entrada: json.RawMessage(`{"pergunta":"documentos?"}`)}
	c := novoCenario(t, iateste.Chamadas(consulta), iateste.Chamadas(enviarTexto("2", "RG e CPF.")), iateste.Texto(""))
	base := &baseFalsa{tem: true, trechos: []Trecho{{Conteudo: "RG e CPF", Nota: 0.9, Fonte: "Checklist"}}}
	c.turno.Conhecimento = base
	if code, r := c.telaDeTeste(t, true).testar(t, "admin-a", "documentos?", "publicada"); code != http.StatusOK || len(r.Respostas) != 1 {
		t.Fatalf("testar = %d %+v", code, r)
	}
	if base.pergunta == "" || !base.ensaio {
		t.Errorf("busca do ensaio: pergunta %q, ensaio %v; quero a busca marcada como ensaio", base.pergunta, base.ensaio)
	}
}

// O material do veto não repete trecho e para no teto, mesmo com várias consultas no turno.
func TestGuardarMaterial_SemRepetirEAteOTeto(t *testing.T) {
	e := &execucao{}
	e.guardarMaterial([]Trecho{{Conteudo: "RG e CPF"}, {Conteudo: "RG e CPF"}})
	e.guardarMaterial([]Trecho{{Conteudo: "RG e CPF"}, {Conteudo: "Consulta: R$ 300"}})
	if !slices.Equal(e.material, []string{"RG e CPF", "Consulta: R$ 300"}) {
		t.Fatalf("material = %q, quero sem repetição", e.material)
	}
	grande := strings.Repeat("a", tetoMaterial-10)
	e.guardarMaterial([]Trecho{{Conteudo: grande}, {Conteudo: "cabe"}})
	total := 0
	for _, m := range e.material {
		total += utf8.RuneCountInString(m)
	}
	if total > tetoMaterial || !slices.Contains(e.material, "cabe") || slices.Contains(e.material, grande) {
		t.Errorf("material com %d caracteres (teto %d): %d trechos", total, tetoMaterial, len(e.material))
	}
}
