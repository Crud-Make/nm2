package registros

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// dimensoesDeValor são as dimensões cujo valor é do domínio (nome, status, prioridade, espaço, lista, pasta): a
// interpretação não pode afirmar nenhum deles sem evidência. As situações (de prazo, de responsável) ficam de fora:
// são classes do código ("nulo", "valido"), não valores da origem.
var dimensoesDeValor = []string{"responsaveis", "status", "prioridades", "espacos", "listas", "pastas"}

// valoresConhecidos lê os valores do domínio que a pessoa pode ver nas duas bases, só para a conferência da
// interpretação reprovar valor fora das evidências escolhidas (inclusive em minúscula); nunca vão para a resposta. Só
// consulta quando o responder traz interpretação. Falha de leitura devolve ok=false, e a interpretação sai
// (prevalece a segurança). Valor que a pessoa não vê não entra: ampliar exigiria ler com privilégio maior.
func (a *Agente) valoresConhecidos(ctx context.Context, quem sessao.Identidade, entrada []byte) (valores []string, ok bool) {
	var cru struct {
		Interpretacao *json.RawMessage `json:"interpretacao"`
	}
	if json.Unmarshal(entrada, &cru) != nil || cru.Interpretacao == nil {
		return nil, true
	}
	for _, base := range []string{historico.BaseHistorico, historico.BaseAtual} {
		v, err := a.h.ValoresDosFiltros(ctx, quem, historico.EntidadeTarefa, base, pgtype.UUID{})
		if errors.Is(err, historico.ErrBaseAtualRestrita) {
			continue // a pessoa não vê a base: nenhuma evidência dela, e os valores dela não lhe são mostrados
		}
		if err != nil {
			slog.WarnContext(ctx, "agente_interno.registros.fatos", "valores", "indisponiveis", "base", base)
			return nil, false
		}
		for _, d := range dimensoesDeValor {
			for _, vc := range v.Dimensoes[d] {
				if vc.Valor != nil {
					valores = juntar(valores, []string{*vc.Valor})
				}
			}
		}
	}
	return valores, true
}
