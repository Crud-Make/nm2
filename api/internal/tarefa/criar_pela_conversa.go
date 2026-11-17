package tarefa

import (
	"context"
	"crypto/rand"
	"net/http"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// motivoConversa vai no motivo da tarefa: o CHECK da 0075 pede motivo e chave em toda origem que não é pessoa.
const motivoConversa = "Pedida pela pessoa na conversa com o agente da equipe"

// CriarPelaConversa grava a tarefa que a pessoa pediu ao agente da equipe (spec 057), com origem agente_interno e as
// mesmas conferências da rota: descrição, prioridade, prazo, responsável do escritório e a lista que ela vê. Prioridade
// vazia vira média; sem Chave, a chave de origem é aleatória. A recusa de regra é ErrRegraClickNM (422); vínculo de fora, ErrVinculo.
func CriarPelaConversa(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, n Nova) (Tarefa, error) {
	if n.Prioridade == "" {
		n.Prioridade = "media"
	}
	titulo := descricaoInvalida(n.Descricao)
	if titulo == "" && !prioridades[n.Prioridade] {
		titulo = tituloPrioridade
	}
	if titulo == "" {
		titulo = conferirDatasETipo(n.Inicio, n.Prazo, n.Tipo, n.TipoID)
	}
	if titulo != "" {
		return Tarefa{}, &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: titulo}
	}
	if n.Chave == "" {
		n.Chave = rand.Text()
	}
	return criarComOrigem(ctx, b, d, quem, n, OrigemAgenteInterno, motivoConversa)
}
