package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ErrComprovanteNaoEncontrado vira 404: o comprovante não existe neste escritório.
var ErrComprovanteNaoEncontrado = errors.New("comprovante não encontrado")

// situacoesComprovante são as do CHECK da 0118.
var situacoesComprovante = map[string]bool{"novo": true, "confirmado": true, "descartado": true}

// Comprovante é o schema Comprovante do contrato.
type Comprovante struct {
	ID             string             `json:"id"`
	Contato        Contato            `json:"contato"`
	MensagemID     string             `json:"mensagemId"`
	ValorCentavos  *int64             `json:"valorCentavos,omitempty"`
	PagoEm         string             `json:"pagoEm,omitempty"`
	Banco          *string            `json:"banco,omitempty"`
	Pagador        *string            `json:"pagador,omitempty"`
	TemImagem      bool               `json:"temImagem"`
	Confianca      string             `json:"confianca"`
	Situacao       string             `json:"situacao"`
	Motivo         *string            `json:"motivo,omitempty"`
	ParcelaID      string             `json:"parcelaId,omitempty"`
	DecididoEm     *time.Time         `json:"decididoEm,omitempty"`
	RecebidoEm     time.Time          `json:"recebidoEm"`
	Sugestao       *SugestaoParcela   `json:"sugestao,omitempty"`
	MotivoSugestao string             `json:"motivoSugestao,omitempty"`
	Repetido       *PagamentoRepetido `json:"repetido,omitempty"`
}

// ListarComprovantes devolve até 100 comprovantes da situação pedida; os novos levam a sugestão viva (item 25) e o
// pagamento que podem estar repetindo (item 26a).
func ListarComprovantes(ctx context.Context, b Banco, tenant pgtype.UUID, situacao string) ([]Comprovante, error) {
	linhas, err := db.New(b).ListarComprovantes(ctx, db.ListarComprovantesParams{TenantID: tenant, Situacao: situacao})
	if err != nil {
		return nil, fmt.Errorf("listar comprovantes: %w", err)
	}
	itens := make([]Comprovante, 0, len(linhas))
	for _, l := range linhas {
		c := Comprovante{
			ID: l.ID.String(), Contato: Contato{ID: l.ContatoID.String(), Nome: l.ContatoNome}, MensagemID: l.MensagemID.String(),
			ValorCentavos: centavos(l.ValorCentavos), PagoEm: dataISO(l.PagoEm), Banco: textoDe(l.Banco),
			Pagador: textoDe(l.Pagador), TemImagem: l.TemImagem, Confianca: l.Confianca, Situacao: l.Situacao,
			Motivo: textoDe(l.Motivo), DecididoEm: instante(l.DecididoEm), RecebidoEm: l.RecebidoEm.Time, Repetido: repetidoDe(l),
		}
		if l.ParcelaID.Valid {
			c.ParcelaID = l.ParcelaID.String()
		}
		if l.Situacao == "novo" {
			c.Sugestao, c.MotivoSugestao = sugestaoDa(l)
		}
		itens = append(itens, c)
	}
	return itens, nil
}

func listarComprovantesHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		situacao := r.URL.Query().Get("situacao")
		if situacao == "" {
			situacao = "novo"
		}
		if !situacoesComprovante[situacao] {
			sessao.Problema(w, http.StatusBadRequest, "Situação inválida")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		itens, err := ListarComprovantes(r.Context(), b, tenant, situacao)
		if err != nil {
			falhar(w, r, "listar comprovantes", err)
			return
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}
