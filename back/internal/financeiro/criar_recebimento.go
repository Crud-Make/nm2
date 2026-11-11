package financeiro

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// ErrReferencia é cliente, processo ou responsável fora do escritório: a FK composta recusa; vira 422 com o título.
type ErrReferencia struct{ Titulo string }

func (e *ErrReferencia) Error() string { return e.Titulo }

// títulos por FK da 0093 (nome padrão do Postgres).
var referencias = map[string]string{
	"recebimentos_tenant_id_cliente_id_fkey":     "Cliente não encontrado",
	"recebimentos_tenant_id_processo_id_fkey":    "Processo não encontrado",
	"recebimentos_tenant_id_responsavel_id_fkey": "Responsável não encontrado",
}

// CriarRecebimento grava o recebimento (itens 30 e 31); a mesma chave devolve o já criado.
func CriarRecebimento(ctx context.Context, b Banco, quem sessao.Identidade, p db.CriarRecebimentoParams) (Recebimento, error) {
	p.TenantID, p.CriadoPor = quem.TenantID, quem.UsuarioID
	id, err := db.New(b).CriarRecebimento(ctx, p)
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" && referencias[pg.ConstraintName] != "" {
		return Recebimento{}, &ErrReferencia{referencias[pg.ConstraintName]}
	}
	if err != nil {
		return Recebimento{}, fmt.Errorf("criar recebimento: %w", err)
	}
	return VerRecebimento(ctx, b, quem.TenantID, id, time.Now())
}

type corpoRecebimento struct {
	Tipo                   string  `json:"tipo"`
	ClienteID              string  `json:"clienteId"`
	TipoPagamento          *string `json:"tipoPagamento"`
	ProcessoID             *string `json:"processoId"`
	ResponsavelID          *string `json:"responsavelId"`
	NumeroBeneficio        *string `json:"numeroBeneficio"`
	TipoBeneficio          *string `json:"tipoBeneficio"`
	NumeroProcesso         *string `json:"numeroProcesso"`
	Tribunal               *string `json:"tribunal"`
	Vara                   *string `json:"vara"`
	BancoResponsavel       *string `json:"bancoResponsavel"`
	SituacaoAtual          *string `json:"situacaoAtual"`
	Observacoes            *string `json:"observacoes"`
	DataDeferimento        *string `json:"dataDeferimento"`
	DataPrevistaPagamento  *string `json:"dataPrevistaPagamento"`
	DataExpedicao          *string `json:"dataExpedicao"`
	DataMigracaoRpv        *string `json:"dataMigracaoRpv"`
	ValorMensalCentavos    *int64  `json:"valorMensalCentavos"`
	ValorAtrasadosCentavos *int64  `json:"valorAtrasadosCentavos"`
	ValorCentavos          *int64  `json:"valorCentavos"`
	PrazoEsperadoDias      *int32  `json:"prazoEsperadoDias"`
}

// params confere o corpo: 400 no formato (uuid, data), 422 na regra (cliente, tipo, tamanho, valor).
func (c corpoRecebimento) params() (db.CriarRecebimentoParams, int, string) {
	p := db.CriarRecebimentoParams{Tipo: c.Tipo, PrazoEsperadoDias: 60}
	if c.ClienteID == "" {
		return p, http.StatusUnprocessableEntity, "Informe o cliente"
	}
	if p.ClienteID.Scan(c.ClienteID) != nil || !uuidOpcional(c.ProcessoID, &p.ProcessoID) || !uuidOpcional(c.ResponsavelID, &p.ResponsavelID) {
		return p, http.StatusBadRequest, "Identificador inválido"
	}
	if c.Tipo != "administrativo" && c.Tipo != "judicial" {
		return p, http.StatusUnprocessableEntity, "Tipo deve ser administrativo ou judicial"
	}
	if c.TipoPagamento != nil && *c.TipoPagamento != "rpv" && *c.TipoPagamento != "precatorio" {
		return p, http.StatusUnprocessableEntity, "Tipo de pagamento deve ser rpv ou precatorio"
	}
	if st, t := c.numeros(&p); t != "" {
		return p, st, t
	}
	p.TipoPagamento = textoOpcional(c.TipoPagamento)
	if st, t := c.textos(&p); t != "" {
		return p, st, t
	}
	st, t := c.datas(&p)
	return p, st, t
}

// numeros confere prazo (> 0, padrão 60) e valores (>= 0), como os CHECKs da 0093.
func (c corpoRecebimento) numeros(p *db.CriarRecebimentoParams) (int, string) {
	if c.PrazoEsperadoDias != nil {
		if *c.PrazoEsperadoDias < 1 {
			return http.StatusUnprocessableEntity, "O prazo esperado deve ser maior que zero"
		}
		p.PrazoEsperadoDias = *c.PrazoEsperadoDias
	}
	for _, v := range []*int64{c.ValorMensalCentavos, c.ValorAtrasadosCentavos, c.ValorCentavos} {
		if v != nil && *v < 0 {
			return http.StatusUnprocessableEntity, "Valor não pode ser negativo"
		}
	}
	p.ValorMensalCentavos, p.ValorAtrasadosCentavos = inteiro(c.ValorMensalCentavos), inteiro(c.ValorAtrasadosCentavos)
	p.ValorCentavos = inteiro(c.ValorCentavos)
	return 0, ""
}

func (c corpoRecebimento) textos(p *db.CriarRecebimentoParams) (int, string) {
	campos := []struct {
		v       *string
		max     int
		destino *pgtype.Text
	}{
		{c.NumeroBeneficio, 60, &p.NumeroBeneficio}, {c.TipoBeneficio, 200, &p.TipoBeneficio},
		{c.NumeroProcesso, 60, &p.NumeroProcesso}, {c.Tribunal, 200, &p.Tribunal}, {c.Vara, 200, &p.Vara},
		{c.BancoResponsavel, 200, &p.BancoResponsavel}, {c.SituacaoAtual, 500, &p.SituacaoAtual}, {c.Observacoes, 2000, &p.Observacoes},
	}
	for _, f := range campos {
		*f.destino = textoOpcional(f.v)
		if utf8.RuneCountInString(f.destino.String) > f.max || temNUL(f.destino.String) {
			return http.StatusUnprocessableEntity, fmt.Sprintf("Texto acima de %d caracteres", f.max)
		}
	}
	return 0, ""
}

func (c corpoRecebimento) datas(p *db.CriarRecebimentoParams) (int, string) {
	for v, destino := range map[*string]*pgtype.Date{
		c.DataDeferimento: &p.DataDeferimento, c.DataPrevistaPagamento: &p.DataPrevistaPagamento,
		c.DataExpedicao: &p.DataExpedicao, c.DataMigracaoRpv: &p.DataMigracaoRpv,
	} {
		if v == nil || *v == "" {
			continue
		}
		t, err := time.Parse(time.DateOnly, *v)
		if err != nil {
			return http.StatusBadRequest, "Data inválida"
		}
		*destino = pgtype.Date{Time: t, Valid: true}
	}
	return 0, ""
}

func criarRecebimentoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var chave pgtype.UUID
		if h := r.Header.Get("Idempotency-Key"); h != "" && chave.Scan(h) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
			return
		}
		var c corpoRecebimento
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		p, st, titulo := c.params()
		if titulo != "" {
			sessao.Problema(w, st, titulo)
			return
		}
		p.ChaveIdempotencia = texto(idOuVazio(chave))
		quem, _ := sessao.Ler(r.Context())
		rec, err := CriarRecebimento(r.Context(), b, quem, p)
		if err != nil {
			falhar(w, r, "criar recebimento", err)
			return
		}
		responder(w, http.StatusCreated, rec)
	}
}

func uuidOpcional(s *string, destino *pgtype.UUID) bool {
	return s == nil || *s == "" || destino.Scan(*s) == nil
}

func textoOpcional(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return texto(strings.TrimSpace(*s))
}

func inteiro(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}
