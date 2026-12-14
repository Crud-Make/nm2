package financeiro

import (
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/financeiro/internal/db"
)

// ErrRecebimentoNaoEncontrado é o recebimento de outro escritório ou inexistente; o handler traduz em 404.
var ErrRecebimentoNaoEncontrado = errors.New("recebimento não encontrado")

// Cliente é a pasta do recebimento (schema ClienteRecebimento).
type Cliente struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Recebimento é o schema Recebimento do contrato. ValorAguardandoCentavos e DiasParaPagamento são calculados na
// leitura, nunca gravados (itens 33 e 34); DiasParaPagamento nil = "sem previsão".
type Recebimento struct {
	ID                      string     `json:"id"`
	Tipo                    string     `json:"tipo"`
	TipoPagamento           string     `json:"tipoPagamento,omitempty"`
	Cliente                 Cliente    `json:"cliente"`
	ProcessoID              string     `json:"processoId,omitempty"`
	NumeroBeneficio         string     `json:"numeroBeneficio,omitempty"`
	TipoBeneficio           string     `json:"tipoBeneficio,omitempty"`
	DataDeferimento         string     `json:"dataDeferimento,omitempty"`
	DataPrevistaPagamento   string     `json:"dataPrevistaPagamento,omitempty"`
	ValorMensalCentavos     *int64     `json:"valorMensalCentavos,omitempty"`
	ValorAtrasadosCentavos  *int64     `json:"valorAtrasadosCentavos,omitempty"`
	NumeroProcesso          string     `json:"numeroProcesso,omitempty"`
	Tribunal                string     `json:"tribunal,omitempty"`
	Vara                    string     `json:"vara,omitempty"`
	DataExpedicao           string     `json:"dataExpedicao,omitempty"`
	DataMigracaoRpv         string     `json:"dataMigracaoRpv,omitempty"`
	PrazoEsperadoDias       int32      `json:"prazoEsperadoDias"`
	ValorCentavos           *int64     `json:"valorCentavos,omitempty"`
	BancoResponsavel        string     `json:"bancoResponsavel,omitempty"`
	SituacaoAtual           string     `json:"situacaoAtual,omitempty"`
	Status                  string     `json:"status"`
	Responsavel             *Pessoa    `json:"responsavel,omitempty"`
	Observacoes             string     `json:"observacoes,omitempty"`
	ValorAguardandoCentavos int64      `json:"valorAguardandoCentavos"`
	DiasParaPagamento       *int       `json:"diasParaPagamento"`
	CriadoEm                time.Time  `json:"criadoEm"`
	AtualizadoEm            time.Time  `json:"atualizadoEm"`
	PagoEm                  *time.Time `json:"pagoEm,omitempty"`
}

func recebimentoDe(l db.ListarRecebimentosRow, hoje time.Time) Recebimento {
	r := Recebimento{
		ID: l.ID.String(), Tipo: l.Tipo, TipoPagamento: l.TipoPagamento.String,
		Cliente: Cliente{l.ClienteID.String(), l.ClienteNome}, ProcessoID: idOuVazio(l.ProcessoID),
		NumeroBeneficio: l.NumeroBeneficio.String, TipoBeneficio: l.TipoBeneficio.String,
		DataDeferimento: dataISO(l.DataDeferimento), DataPrevistaPagamento: dataISO(l.DataPrevistaPagamento),
		ValorMensalCentavos: centavos(l.ValorMensalCentavos), ValorAtrasadosCentavos: centavos(l.ValorAtrasadosCentavos),
		NumeroProcesso: l.NumeroProcesso.String, Tribunal: l.Tribunal.String, Vara: l.Vara.String,
		DataExpedicao: dataISO(l.DataExpedicao), DataMigracaoRpv: dataISO(l.DataMigracaoRpv), PrazoEsperadoDias: l.PrazoEsperadoDias,
		ValorCentavos: centavos(l.ValorCentavos), BancoResponsavel: l.BancoResponsavel.String,
		SituacaoAtual: l.SituacaoAtual.String, Status: l.Status, Responsavel: pessoa(l.ResponsavelID, l.ResponsavelNome),
		Observacoes: l.Observacoes.String, CriadoEm: l.CriadoEm.Time, AtualizadoEm: l.AtualizadoEm.Time,
	}
	if l.PagoEm.Valid {
		r.PagoEm = &l.PagoEm.Time
	}
	r.ValorAguardandoCentavos, r.DiasParaPagamento = aguardando(l, hoje)
	return r
}

// aguardando é o valor que falta entrar (item 33) e os dias até o pagamento (item 34): o administrativo pela data
// prevista; o judicial pelo prazo esperado menos os dias desde a migração para RPV. Sem a data, nil ("sem previsão").
func aguardando(l db.ListarRecebimentosRow, hoje time.Time) (int64, *int) {
	if l.Tipo == "administrativo" {
		if !l.DataPrevistaPagamento.Valid {
			return l.ValorAtrasadosCentavos.Int64, nil
		}
		d := dias(hoje, l.DataPrevistaPagamento.Time)
		return l.ValorAtrasadosCentavos.Int64, &d
	}
	if !l.DataMigracaoRpv.Valid {
		return l.ValorCentavos.Int64, nil
	}
	d := int(l.PrazoEsperadoDias) - dias(l.DataMigracaoRpv.Time, hoje)
	return l.ValorCentavos.Int64, &d
}

// dias conta os dias de calendário de de até ate (datas à meia-noite UTC).
func dias(de, ate time.Time) int { return int(ate.Sub(de).Hours() / 24) }

func dataISO(d pgtype.Date) string {
	if !d.Valid {
		return ""
	}
	return d.Time.Format(time.DateOnly)
}

func centavos(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}
