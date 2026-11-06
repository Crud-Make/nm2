package minutas

// TEMPORÁRIO até o merge do back-analise.
const (
	TipoLoteMinuta     = "minuta"
	TipoLoteAnalise    = "analise"
	TipoLoteMalaDireta = "mala_direta"
	LoteConcluido      = "concluido"
)

type LinhaLote struct {
	Numero      int               `json:"numero"`
	ContatoID   string            `json:"contatoId,omitempty"`
	ContatoNome string            `json:"contatoNome,omitempty"`
	MinutaID    string            `json:"minutaId,omitempty"`
	Estado      string            `json:"estado"`
	Motivo      string            `json:"motivo,omitempty"`
	Valores     map[string]string `json:"valores"`
}
