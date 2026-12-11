package ligacao

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

const prazoParecer = 2 * time.Minute

// nucleo é igual para todo nicho (spec 050, item 5); o público vem do nicho, no fim.
const nucleo = `Você lê a transcrição de uma ligação feita pela equipe do escritório para um cliente e escreve o parecer.
Regras:
- Nunca invente. O que não foi dito fica null (texto) ou lista vazia.
- Áudio ruim, cortado ou confuso: diga em "limitacao" e não deduza o resto.
- Não opine sobre o mérito do caso nem sobre a chance de ganhar.
- "o_que_foi_prometido" é o campo principal: tudo que o escritório se comprometeu a fazer, com o prazo dito.
- Você só propõe: nada aqui vira tarefa, prazo ou compromisso sozinho.
Responda só com um objeto JSON, sem texto fora dele, com os campos:
resumo (string), assunto (string), o_que_o_cliente_queria (string), o_que_foi_prometido (lista de {o_que, quando}),
documentos_pendentes (lista de string), prazos_ou_datas_citados (lista de string), valores_citados (lista de string),
estado_do_cliente (string), precisa_de_atencao (boolean), proximo_passo_sugerido (string), limitacao (string ou null),
qualificacao ({orcamento, decisor, necessidade, prazo}: o que o cliente disse sobre quanto pode pagar, quem decide,
o que precisa e para quando; cada um string ou null).`

func (s *Servico) pedidoParecer(texto string) ia.Pedido {
	estavel := nucleo
	if s.ia.Publico != "" {
		estavel += "\n\nQuem é o escritório:\n" + s.ia.Publico
	}
	return ia.Pedido{Modelo: ia.ModeloConversa, Estavel: estavel, MaxTokens: 2048, Mensagens: []ia.Mensagem{{
		Papel: ia.PapelUsuario, Texto: "Transcrição da ligação:\n" + texto,
	}}}
}

// escreverParecer chama o provedor (decisão 010) e soma o custo, inclusive o da chamada que falhou (item 7).
func (s *Servico) escreverParecer(ctx context.Context, tenant pgtype.UUID, texto string) (Parecer, string, error) {
	ctxIA, cancelar := context.WithTimeout(ctx, prazoParecer)
	defer cancelar()
	r, err := s.ia.Modelo.Conversar(ctxIA, s.pedidoParecer(texto))
	s.ia.Teto.Somar(ctx, tenant, r.Uso.CustoCentavos)
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		slog.WarnContext(ctx, "ligacao: chave da IA recusada", "tenant_id", tenant.String())
		return Parecer{}, "", falhaCredencial
	case errors.Is(err, ia.ErrIndisponivel), errors.Is(err, context.DeadlineExceeded):
		return Parecer{}, "", falhaIAFora
	case err != nil:
		// Só a classe do erro: a mensagem do provedor pode repetir trecho da transcrição.
		slog.WarnContext(ctx, "ligacao: parecer recusado", "tenant_id", tenant.String(), "recusado_por_politica", errors.Is(err, ia.ErrRecusado))
		return Parecer{}, "", falhaFormato
	}
	p, ok := lerParecer(r.Texto)
	if !ok {
		return Parecer{}, "", falhaFormato // item 6: fora do JSON esperado
	}
	return p, r.Uso.Modelo, nil
}

// lerParecer aceita o JSON do item 4, mesmo cercado por crases; sem resumo, sem lista de promessas ou sem
// precisa_de_atencao é formato ruim.
func lerParecer(texto string) (Parecer, bool) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return Parecer{}, false
	}
	var r struct {
		Resumo    string `json:"resumo"`
		Assunto   string `json:"assunto"`
		Queria    string `json:"o_que_o_cliente_queria"`
		Prometido *[]struct {
			OQue   string `json:"o_que"`
			Quando string `json:"quando"`
		} `json:"o_que_foi_prometido"`
		Documentos []string `json:"documentos_pendentes"`
		Prazos     []string `json:"prazos_ou_datas_citados"`
		Valores    []string `json:"valores_citados"`
		Estado     string   `json:"estado_do_cliente"`
		Atencao    *bool    `json:"precisa_de_atencao"`
		Proximo    string   `json:"proximo_passo_sugerido"`
		Limitacao  string   `json:"limitacao"`
		Bant       *Bant    `json:"qualificacao"`
	}
	if json.Unmarshal([]byte(texto[ini:fim+1]), &r) != nil || r.Resumo == "" || r.Prometido == nil || r.Atencao == nil {
		return Parecer{}, false
	}
	p := Parecer{
		Resumo: r.Resumo, Assunto: r.Assunto, OQueOClienteQueria: r.Queria, EstadoDoCliente: r.Estado,
		PrecisaDeAtencao: *r.Atencao, ProximoPassoSugerido: r.Proximo, Limitacao: r.Limitacao,
		OQueFoiPrometido: []Promessa{}, DocumentosPendentes: vazia(r.Documentos),
		PrazosOuDatasCitados: vazia(r.Prazos), ValoresCitados: vazia(r.Valores),
	}
	if r.Bant != nil && *r.Bant != (Bant{}) {
		p.Qualificacao = r.Bant
	}
	for _, pr := range *r.Prometido {
		if pr.OQue != "" {
			p.OQueFoiPrometido = append(p.OQueFoiPrometido, Promessa{OQue: pr.OQue, Quando: pr.Quando})
		}
	}
	return p, true
}

func vazia(l []string) []string {
	if l == nil {
		return []string{}
	}
	return l
}
