package conhecimento

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
)

const (
	tetoVigente      = 16000 // caracteres do oficial e vigente por pergunta (spec 103, item 8)
	maxHistoricos    = 3     // trechos históricos, além dos vigentes (spec 106, item 4)
	prazoDoHistorico = time.Second

	// TetoInstitucional é quantos caracteres os trechos institucionais somam por pergunta. O histórico tem o espaço dele:
	// dividindo o do vigente, ou tirava o que vale hoje ou nunca entrava.
	TetoInstitucional = tetoVigente + maxHistoricos*trechoMaximo
)

// BuscarInstitucional é a busca do Caco só no material do escritório (spec 103, item 2), com o documento pequeno inteiro
// quando cabe no tetoVigente e, depois dele, o que a direção marcou como histórico (spec 106, item 4). O ID do ClickUp na
// pergunta não vale aqui, e a consulta não é gravada: ela roda em toda pergunta e pode ser descartada; o orquestrador
// registra a que foi usada.
func (s *Servico) BuscarInstitucional(ctx context.Context, tenant pgtype.UUID, pergunta string, limite int) (Resultado, error) {
	fontes, err := db.New(s.pool).FontesInstitucionais(ctx, tenant)
	if err != nil {
		return Resultado{}, fmt.Errorf("fontes institucionais: %w", err)
	}
	if len(fontes) == 0 {
		return Resultado{Itens: []Trecho{}, Limiar: Limiar}, nil
	}
	vigentes, historicas := []pgtype.UUID{}, []pgtype.UUID{} // nunca nulas: a lista nula vale para todas as fontes
	for _, f := range fontes {
		if f.Situacao == situacaoOficial {
			vigentes = append(vigentes, f.ID)
		} else {
			historicas = append(historicas, f.ID)
		}
	}
	// Sem LerTravados: a fonte institucional não é de cliente nem traz tarefa do ClickUp (situacoes_fontes.geral).
	b := busca{tenant: tenant, direcao: DaDirecao(ctx), areas: AreasDe(ctx), pergunta: pergunta, fontes: vigentes,
		limite: max(1, min(limite, limiteMaximo)), fonteDe: map[string]pgtype.UUID{}}
	res, err := s.buscarHibrido(ctx, &b)
	if err != nil {
		return Resultado{}, err
	}
	_, inteiro := s.ampliarReformulada(ctx, &b, res, tetoVigente)
	if len(historicas) > 0 {
		inteiro.Itens = semRepetir(slices.Concat(inteiro.Itens, buscarHistorico(ctx, s, b, historicas)))
	}
	return s.comSituacao(ctx, &b, inteiro)
}

// buscarHistorico repete a busca do vigente, com os mesmos filtros de acesso, nas fontes históricas. Não embeda de novo: usa
// o vetor da pergunta e as palavras dela e das reformulações. Falhou ou demorou, o vigente segue sem ele.
func buscarHistorico(ctx context.Context, s *Servico, b busca, fontes []pgtype.UUID) []Trecho {
	ctx, cancelar := context.WithTimeout(ctx, prazoDoHistorico)
	defer cancelar()
	b.fontes, b.limite, b.porSentido, b.porPalavra = fontes, maxHistoricos, nil, nil
	b.pergunta = strings.Join(append([]string{b.pergunta}, reformulacaoDe(ctx).prontas()...), "\n")
	var r Resultado
	var err error
	if b.vetor == "" { // provedor de embedding fora
		r, err = s.buscarSoPorPalavra(ctx, &b, errProvedorFora)
	} else {
		r, err = s.juntarBuscas(ctx, &b)
	}
	if err != nil {
		slog.WarnContext(ctx, "conhecimento: material histórico", "tenant_id", b.tenant.String(), "erro", err)
	}
	return r.Itens
}
