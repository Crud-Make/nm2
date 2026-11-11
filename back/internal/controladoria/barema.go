package controladoria

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
)

// Eventos do barema (spec 031, "Valor e medição"): só ids, sem nome nem CPF.
const (
	EventoBaremaAtribuido    = "cliente.barema_atribuido.v1"
	EventoItemBaremaRecebido = "cliente.item_barema_recebido.v1"
	tituloItemNaoEncontrado  = "Item do barema não encontrado"
	tituloAtribuirInvalido   = "Escolha um modelo de barema"
	tituloMarcarInvalido     = "Dados do item inválidos"
	tituloStatusItemInvalido = "Status do item inválido: pendente ou recebido"
	corpoMaxBarema           = 1024
	statusItemPendente       = "pendente"
	statusItemRecebido       = "recebido"
)

var (
	eventoBaremaAtribuido    = eventos.Declarar(EventoBaremaAtribuido)
	eventoItemBaremaRecebido = eventos.Declarar(EventoItemBaremaRecebido)
)

// ErrItemNaoEncontrado vira 404: inexistente, de outro escritório ou de pasta arquivada.
var ErrItemNaoEncontrado = errors.New("item do barema não encontrado")

// Progresso são os documentos recebidos/total da pasta; Percentual ausente = "sem barema" (cenário 3), nunca 100%.
type Progresso struct {
	Recebidos  int64  `json:"recebidos"`
	Total      int64  `json:"total"`
	Percentual *int64 `json:"percentual,omitempty"`
}

// progresso calcula recebidos ÷ total arredondado como o Math.round do NM ONE (cenário 28, `useControladoria.ts:91`).
func progresso(recebidos, total int64) Progresso {
	p := Progresso{Recebidos: recebidos, Total: total}
	if total > 0 {
		pct := (recebidos*200 + total) / (total * 2)
		p.Percentual = &pct
	}
	return p
}

// ItemBarema é um documento do checklist da pasta (schema ItemBarema do contrato).
type ItemBarema struct {
	ID            string    `json:"id"`
	Modelo        string    `json:"modelo"`
	Rotulo        string    `json:"rotulo"`
	Ordem         int32     `json:"ordem"`
	Status        string    `json:"status"`
	AtualizadoPor string    `json:"atualizadoPor,omitempty"`
	AtualizadoEm  time.Time `json:"atualizadoEm"`
}

// Barema é o checklist da pasta com o progresso.
type Barema struct {
	Progresso
	Itens []ItemBarema `json:"itens"`
}

// chaveValida confere a Idempotency-Key opcional das escritas do barema (uuid); a repetição é segura por natureza.
func chaveValida(chave string) bool {
	var u pgtype.UUID
	return chave == "" || u.Scan(chave) == nil
}

// uuidDoCaminho lê o {id}; malformado vira 404 como o inexistente.
func uuidDoCaminho(s string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	return id, id.Scan(s) == nil
}
