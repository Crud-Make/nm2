package audiencia

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxAcordo é o corpo-max do PUT do acordo e do pós no contrato.
const corpoMaxAcordo = 8192

const tituloMinimoAcimaDoMaximo = "O valor mínimo não pode passar do máximo"

// ErrMinimoAcimaDoMaximo vira 422 (033-C, item 22).
var ErrMinimoAcimaDoMaximo = errors.New("valor mínimo acima do máximo")

// teto é o maior valor de numeric(14,2).
var teto = big.NewRat(99999999999999, 100)

// Acordo é a aba Acordo (schema AcordoAudiencia); null é "não informado".
type Acordo struct {
	PossuiProposta            *bool          `json:"possuiProposta"`
	ClienteAutorizaNegociacao *bool          `json:"clienteAutorizaNegociacao"`
	ValorMinimo               pgtype.Numeric `json:"valorMinimo"`
	ValorMaximo               pgtype.Numeric `json:"valorMaximo"`
	Observacoes               *string        `json:"observacoes"`
}

// validar devolve o título do 422, ou "" quando o acordo é aceito (item 22).
func (a Acordo) validar() string {
	minimo, okMin := valor(a.ValorMinimo)
	maximo, okMax := valor(a.ValorMaximo)
	if !okMin || !okMax {
		return "Valor do acordo inválido: nunca negativo e com até 2 casas"
	}
	if a.Observacoes != nil && len(*a.Observacoes) > 4000 {
		return "Observações longas demais"
	}
	if minimo != nil && maximo != nil && minimo.Cmp(maximo) > 0 {
		return tituloMinimoAcimaDoMaximo
	}
	return ""
}

// valor lê o número como fração exata; nulo é aceito (nil, true). Negativo, mais de 2 casas ou acima do teto não.
func valor(n pgtype.Numeric) (*big.Rat, bool) {
	if !n.Valid {
		return nil, true
	}
	if n.NaN || n.InfinityModifier != pgtype.Finite || n.Int == nil {
		return nil, false
	}
	r := new(big.Rat).SetInt(n.Int)
	escala := new(big.Rat).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(abs(n.Exp))), nil))
	if n.Exp >= 0 {
		r.Mul(r, escala)
	} else {
		r.Quo(r, escala)
	}
	centavos := new(big.Rat).Mul(r, big.NewRat(100, 1))
	return r, r.Sign() >= 0 && centavos.IsInt() && r.Cmp(teto) <= 0
}

func abs(x int32) int32 {
	if x < 0 {
		return -x
	}
	return x
}

func boolOuNulo(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

func textoPtr(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return textoOuNulo(*s)
}

func ptrBool(b pgtype.Bool) *bool {
	if !b.Valid {
		return nil
	}
	return &b.Bool
}

func ptrTexto(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

// SalvarAcordo grava o acordo inteiro; vale a última gravação (cenário 35). Outro escritório é ErrNaoEncontrada.
func SalvarAcordo(ctx context.Context, b Banco, tenantID, id pgtype.UUID, a Acordo) (Acordo, error) {
	if t := a.validar(); t == tituloMinimoAcimaDoMaximo {
		return Acordo{}, ErrMinimoAcimaDoMaximo
	}
	l, err := db.New(b).SalvarAcordo(ctx, db.SalvarAcordoParams{
		PossuiProposta: boolOuNulo(a.PossuiProposta), ClienteAutoriza: boolOuNulo(a.ClienteAutorizaNegociacao),
		ValorMinimo: a.ValorMinimo, ValorMaximo: a.ValorMaximo, Observacoes: textoPtr(a.Observacoes),
		TenantID: tenantID, ID: id,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Acordo{}, ErrNaoEncontrada
	}
	if err != nil {
		return Acordo{}, fmt.Errorf("salvar acordo: %w", err)
	}
	return Acordo{ptrBool(l.PossuiPropostaAcordo), ptrBool(l.ClienteAutorizaNegociacao), l.ValorMinimoAcordo,
		l.ValorMaximoAcordo, ptrTexto(l.ObservacoesAcordo)}, nil
}

func salvarAcordoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloNaoEncontrada)
		if !ok {
			return
		}
		if !daSessao(w, r, b, id) {
			return
		}
		var a Acordo
		if err := lerCorpo(r, &a); err != nil {
			recusarCorpo(w, err)
			return
		}
		if t := a.validar(); t != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, t)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		salvo, err := SalvarAcordo(r.Context(), b, tenant, id, a)
		switch {
		case errors.Is(err, ErrNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		case err != nil:
			falhar(w, r, "salvar acordo", err)
		default:
			responder(w, http.StatusOK, salvo)
		}
	}
}

// daSessao responde 404 à audiência de outro escritório antes de ler o corpo (gate entre tenants).
func daSessao(w http.ResponseWriter, r *http.Request, b Banco, id pgtype.UUID) bool {
	tenant, _ := sessao.TenantID(r.Context())
	existe, err := db.New(b).AudienciaExiste(r.Context(), db.AudienciaExisteParams{TenantID: tenant, ID: id})
	if err != nil {
		falhar(w, r, "conferir audiência", err)
		return false
	}
	if !existe {
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
	}
	return existe
}
