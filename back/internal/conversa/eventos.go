package conversa

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Eventos de mudança na conversa que vão ao barramento (spec 043-B) junto do aviso em tempo real.
var (
	eventoEtiquetasDefinidas = eventos.Declarar(AvisoEtiquetasDefinidas)
	eventoNotaCriada         = eventos.Declarar(AvisoNotaCriada)
	eventoAgenteTrocado      = eventos.Declarar(AvisoAgenteTrocado)
)

// publicarNaConversa publica o fato que se repete na mesma conversa (etiquetas, troca de agente): a chave leva o
// instante para cada ocorrência ser um evento.
func publicarNaConversa(ctx context.Context, tx pgx.Tx, tenant, conversa pgtype.UUID, nome eventos.Nome) error {
	return eventos.Publicar(ctx, tx, tenant, eventos.Evento{
		Nome: nome, Chave: conversa.String() + "|" + time.Now().UTC().Format(time.RFC3339Nano),
		Dados: eventos.Dados{"conversaId": conversa.String()},
	})
}
