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

// nomesConhecidos lê os responsáveis que a pessoa pode ver nas duas bases, só para a conferência da interpretação
// reprovar nome fora das evidências escolhidas (inclusive em minúscula); nunca vão para a resposta. Só consulta quando
// o responder traz interpretação. Falha de leitura devolve ok=false, e a interpretação sai (prevalece a segurança).
func (a *Agente) nomesConhecidos(ctx context.Context, quem sessao.Identidade, entrada []byte) (nomes []string, ok bool) {
	var cru struct {
		Interpretacao *json.RawMessage `json:"interpretacao"`
	}
	if json.Unmarshal(entrada, &cru) != nil || cru.Interpretacao == nil {
		return nil, true
	}
	vistos := map[string]bool{}
	for _, base := range []string{historico.BaseHistorico, historico.BaseAtual} {
		v, err := a.h.ValoresDosFiltros(ctx, quem, historico.EntidadeTarefa, base, pgtype.UUID{})
		if errors.Is(err, historico.ErrBaseAtualRestrita) {
			continue // a pessoa não vê a base: nenhuma evidência dela, e os nomes dela não lhe são mostrados
		}
		if err != nil {
			slog.WarnContext(ctx, "agente_interno.registros.fatos", "nomes", "indisponiveis", "base", base)
			return nil, false
		}
		for _, vc := range v.Dimensoes["responsaveis"] {
			if vc.Valor != nil && *vc.Valor != "" && !vistos[*vc.Valor] {
				vistos[*vc.Valor] = true
				nomes = append(nomes, *vc.Valor)
			}
		}
	}
	return nomes, true
}
