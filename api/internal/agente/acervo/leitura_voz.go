package acervo

import (
	"context"
	"encoding/json"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FerramentasDeLeitura são as do Drive que a voz ao vivo também usa (spec 081): só leitura, nada de importar.
var FerramentasDeLeitura = []ia.Ferramenta{EstadoDrive, BuscarArquivosDrive, ListarPastaDrive, LerDocumento}

// ExecutarLeitura roda uma ferramenta de leitura do Drive fora do laço do modelo; tratada=false se não for dela ou se o
// Drive não estiver ligado.
func (a *Agente) ExecutarLeitura(ctx context.Context, quem sessao.Identidade, nome string, entrada json.RawMessage) (r ia.Resultado, tratada bool) {
	if nome == ImportarPastaDrive.Nome {
		return r, false
	}
	r, _, tratada = a.chamarDoDrive(ctx, ia.Chamada{Nome: nome, Entrada: entrada}, equipe.Pedido{Quem: quem})
	return r, tratada
}
