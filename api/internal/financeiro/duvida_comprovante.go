package financeiro

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
)

// Dúvidas que só a pessoa resolve antes de confirmar (enum do contrato).
const (
	duvidaValor    = "valor_diferente"
	duvidaRepetido = "pagamento_repetido"
)

// PagamentoRepetido é o comprovante já confirmado que pode ser do mesmo pagamento, com a parcela que ele baixou (item 26a).
type PagamentoRepetido struct {
	ComprovanteID string           `json:"comprovanteId"`
	ConfirmadoEm  time.Time        `json:"confirmadoEm"`
	MesmaImagem   bool             `json:"mesmaImagem"`
	Cliente       string           `json:"cliente"`
	Parcela       *SugestaoParcela `json:"parcela,omitempty"`
}

// ErrDuvida é o confirmar que espera a pessoa decidir (schema DuvidaComprovante); vira 409 com o que a tela mostra.
type ErrDuvida struct {
	Status                   int                `json:"status"`
	Titulo                   string             `json:"title"`
	Duvidas                  []string           `json:"duvidas"`
	ParcelaID                string             `json:"parcelaId,omitempty"`
	ValorComprovanteCentavos *int64             `json:"valorComprovanteCentavos,omitempty"`
	ValorParcelaCentavos     *int64             `json:"valorParcelaCentavos,omitempty"`
	Repetido                 *PagamentoRepetido `json:"repetido,omitempty"`
}

func (e *ErrDuvida) Error() string { return e.Titulo }

// repetidoDe monta o outro comprovante achado na query; sem nenhum, nil.
func repetidoDe(l db.ListarComprovantesRow) *PagamentoRepetido {
	if !l.RepID.Valid {
		return nil
	}
	r := &PagamentoRepetido{
		ComprovanteID: l.RepID.String(), ConfirmadoEm: l.RepDecididoEm.Time, MesmaImagem: l.RepMesmaImagem, Cliente: l.RepCliente,
	}
	if l.RepParcelaID.Valid {
		r.Parcela = &SugestaoParcela{
			ParcelaID: l.RepParcelaID.String(), HonorarioID: l.RepHonorarioID.String(), Descricao: l.RepDescricao,
			Numero: l.RepNumero, ValorCentavos: l.RepParcelaCentavos, Vencimento: dataISO(l.RepVencimento),
		}
	}
	return r
}

// conferirDuvidas barra a confirmação enquanto houver dúvida que a pessoa não disse ter visto (itens 26 e 26a);
// parcela inválida é o avulso, que não tem valor a comparar.
func conferirDuvidas(c db.ListarComprovantesRow, parcela pgtype.UUID, valor int64, ciente []string) error {
	d := &ErrDuvida{Status: http.StatusConflict, ValorComprovanteCentavos: centavos(c.ValorCentavos), Repetido: repetidoDe(c)}
	if parcela.Valid {
		d.ParcelaID, d.ValorParcelaCentavos = parcela.String(), &valor
		if !c.ValorCentavos.Valid || c.ValorCentavos.Int64 != valor {
			d.Titulo = "O valor do comprovante é diferente do valor da parcela"
			d.Duvidas = append(d.Duvidas, duvidaValor)
		}
	}
	if d.Repetido != nil {
		d.Titulo = "Este pagamento pode já ter sido confirmado em outro comprovante"
		d.Duvidas = append(d.Duvidas, duvidaRepetido)
	}
	for _, duvida := range d.Duvidas {
		if !slices.Contains(ciente, duvida) {
			return d
		}
	}
	return nil
}

func responderDuvida(w http.ResponseWriter, d *ErrDuvida) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(d.Status)
	if err := json.NewEncoder(w).Encode(d); err != nil {
		slog.Warn("financeiro: escrever resposta", "erro", err) // cliente que já foi embora
	}
}
