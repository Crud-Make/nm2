package registros

import (
	"time"

	"github.com/Crud-Make/nm2/api/internal/historico"
)

// nomeFusoExibido é o fuso dito ao lado de toda data e hora mostrada ao modelo.
const nomeFusoExibido = "America/Sao_Paulo"

// fusoExibido é o fixo de -03:00 do colhido e do módulo historico (o mesmo dia dos filtros): a base de fusos teria
// horário de verão até 2019 e mostraria ao modelo uma hora que a conferência reprovaria.
var fusoExibido = fusoBrasilia

// itemExibido é o item como vai ao modelo: o instante lido vira data brasileira (DD/MM/AAAA) e o texto cru do
// ClickUp (mês/dia, AM/PM) sai da vista quando foi lido; o original segue no banco e na auditoria. Os campos de
// fora sombreiam os de mesmo nome do item (encoding/json: o mais raso vence).
type itemExibido struct {
	historico.ItemRegistro
	InicioTexto        *string `json:"inicioTexto,omitempty"`
	PrazoTexto         *string `json:"prazoTexto,omitempty"`
	InicioExibido      string  `json:"inicioExibido,omitempty"`
	PrazoExibido       string  `json:"prazoExibido,omitempty"`
	InicioTextoNaoData *string `json:"inicioTextoNaoData,omitempty"`
	PrazoTextoNaoData  *string `json:"prazoTextoNaoData,omitempty"`
}

// chavesDoPrazo e chavesDoInicio são as chaves JSON que guardam o prazo e o início no item como vai ao modelo
// (itemExibido e historico.ItemRegistro): a conferência de ausência (ausencia.go) procura o campo por elas, para
// "não tem prazo" não passar quando o prazo veio em prazoTextoNaoData (R3#29). exibir_chaves_test.go cobra a sincronia.
var (
	chavesDoPrazo  = []string{"prazoEm", "prazoTexto", "prazoExibido", "prazoTextoNaoData"}
	chavesDoInicio = []string{"inicioEm", "inicioTexto", "inicioExibido", "inicioTextoNaoData"}
)

type paginaExibida struct {
	historico.Pagina
	Itens []itemExibido `json:"itens"`
}

// paraModelo troca, numa página, cada item pela versão exibida; outro valor vai como veio.
func paraModelo(v any) any {
	p, ok := v.(historico.Pagina)
	if !ok {
		return v
	}
	itens := make([]itemExibido, len(p.Itens))
	for i, it := range p.Itens {
		itens[i] = itemExibido{ItemRegistro: it, InicioExibido: DataExibida(it.InicioEm), PrazoExibido: DataExibida(it.PrazoEm)}
		if it.InicioEm == nil {
			itens[i].InicioTextoNaoData = it.InicioTexto
		}
		if it.PrazoEm == nil {
			itens[i].PrazoTextoNaoData = it.PrazoTexto
		}
	}
	return paginaExibida{Pagina: p, Itens: itens}
}

// DataExibida é o instante em São Paulo: "DD/MM/AAAA HH:MM (America/Sao_Paulo)", ou só "DD/MM/AAAA" à meia-noite
// local; nulo é vazio.
func DataExibida(t *time.Time) string {
	if t == nil {
		return ""
	}
	l := t.In(fusoExibido)
	if l.Hour() == 0 && l.Minute() == 0 {
		return l.Format("02/01/2006")
	}
	return l.Format("02/01/2006 15:04") + " (" + nomeFusoExibido + ")"
}
