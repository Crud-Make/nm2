package processos

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FerramentasDeLeitura são as de Processos que a voz ao vivo usa (spec 081): sem propor_concluir_prazo.
var FerramentasDeLeitura = []ia.Ferramenta{BuscarProcessos, VerProcessoDaEquipe, LerPrazosEmAberto, ListarParados}

// ExecutarLeitura roda uma ferramenta de leitura fora do laço do modelo; tratada=false se não for de leitura.
func (e *Equipe) ExecutarLeitura(ctx context.Context, quem sessao.Identidade, nome string, entrada json.RawMessage) (ia.Resultado, bool) {
	for _, f := range FerramentasDeLeitura {
		if f.Nome == nome {
			return (&vez{e: e, naVoz: true, p: equipe.Pedido{Quem: quem, Agora: time.Now()}}).chamar(ctx, ia.Chamada{Nome: nome, Entrada: entrada}), true
		}
	}
	return ia.Resultado{}, false
}
