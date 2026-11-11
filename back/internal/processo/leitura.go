package processo

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/processo/internal/db"
)

// Situações da leitura (contrato, LeituraMovimentacao.situacao).
const (
	LeituraLida      = "lida"
	LeituraAConferir = "a_conferir"
)

// AvisarMovimentacaoArgs é o job do Aviso ao cliente; nasce na transação da leitura, nunca pelo modelo (spec 026, cenário 30).
type AvisarMovimentacaoArgs struct {
	TenantID       string `json:"tenant_id"`
	MovimentacaoID string `json:"movimentacao_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (AvisarMovimentacaoArgs) Kind() string { return "movimentacao.avisar" }

// InsertOpts dá um job por movimentação, com as tentativas da infraestrutura.
func (AvisarMovimentacaoArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 5, UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// ParaLer é a movimentação com o processo, como o Leitor e o Aviso precisam; ContatoID inválido é "sem cliente".
type ParaLer struct {
	ID, ProcessoID, ContatoID pgtype.UUID
	NumeroCNJ, Texto          string
	Data                      time.Time
	Ativo, Segredo            bool
	Lida                      bool // já tem leitura, do agente ou da equipe
}

// PrazoLido é o prazo escrito no texto; a data limite sai de DataLimite (cenário 8).
type PrazoLido struct {
	Dias    int
	Corrido bool
}

// NovaLeitura é o que o Leitor grava (cenário 25); Tipo e resumos ficam vazios na "a conferir".
type NovaLeitura struct {
	Situacao, Tipo, ResumoEquipe, ResumoCliente string
	Prazo                                       *PrazoLido
	Modelo                                      string
	TokensEntrada, TokensSaida                  int
	CustoCentavos                               float64
}

// MovimentacaoParaLer traz a movimentação do tenant; de outro tenant, ErrNaoEncontrada.
func MovimentacaoParaLer(ctx context.Context, b db.DBTX, tenant, id pgtype.UUID) (ParaLer, error) {
	l, err := db.New(b).MovimentacaoParaLer(ctx, db.MovimentacaoParaLerParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ParaLer{}, ErrNaoEncontrada
	}
	if err != nil {
		return ParaLer{}, fmt.Errorf("movimentação para ler: %w", err)
	}
	return ParaLer{
		ID: l.ID, ProcessoID: l.ProcessoID, ContatoID: l.ContatoID, NumeroCNJ: l.NumeroCnj, Texto: l.Texto,
		Data: l.DataMovimento.Time, Ativo: l.Situacao == "ativo", Segredo: l.SegredoJustica,
		Lida: l.LeituraID.Valid,
	}, nil
}

// GravarLeitura grava a leitura e o prazo escrito e, se o cliente pode saber, enfileira o aviso na mesma transação
// (cenário 30). false: já havia leitura e nada mudou (cenários 28 e 29).
func GravarLeitura(ctx context.Context, tx pgx.Tx, fila *river.Client[pgx.Tx], tenant pgtype.UUID, m ParaLer, l NovaLeitura) (bool, error) {
	q := db.New(tx)
	_, err := q.GravarLeitura(ctx, db.GravarLeituraParams{
		TenantID: tenant, MovimentacaoID: m.ID, Situacao: l.Situacao, Tipo: textoDaLeitura(l.Tipo),
		ResumoEquipe: textoDaLeitura(l.ResumoEquipe), ResumoCliente: textoDaLeitura(l.ResumoCliente), Modelo: textoDaLeitura(l.Modelo),
		TokensEntrada: int32(l.TokensEntrada), TokensSaida: int32(l.TokensSaida), CustoCentavos: custoDaLeitura(l.CustoCentavos), //nolint:gosec // tokens de uma chamada cabem em int32
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("gravar leitura: %w", err)
	}
	if l.Prazo != nil {
		novos, err := q.GravarPrazoDoLeitor(ctx, db.GravarPrazoDoLeitorParams{
			TenantID: tenant, MovimentacaoID: m.ID, Dias: int32(l.Prazo.Dias), Corrido: l.Prazo.Corrido, //nolint:gosec // 1 a 180, conferido pelo Leitor
			DataLimite: pgtype.Date{Time: DataLimite(m.Data, l.Prazo.Dias, l.Prazo.Corrido), Valid: true},
		})
		if err != nil {
			return false, fmt.Errorf("gravar prazo do leitor: %w", err)
		}
		for _, id := range novos {
			if err := publicarPrazoCriado(ctx, tx, tenant, id, m.ID, m.ProcessoID); err != nil {
				return false, err
			}
		}
	}
	if l.Situacao != LeituraLida || !m.ContatoID.Valid || !m.Ativo || m.Segredo {
		return true, nil
	}
	args := AvisarMovimentacaoArgs{TenantID: tenant.String(), MovimentacaoID: m.ID.String()}
	if _, err := fila.InsertTx(ctx, tx, args, nil); err != nil {
		return false, fmt.Errorf("enfileirar aviso ao cliente: %w", err)
	}
	return true, nil
}

func textoDaLeitura(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

// custoDaLeitura grava o custo em numeric, como as minutas.
func custoDaLeitura(v float64) pgtype.Numeric {
	var n pgtype.Numeric
	_ = n.ScanScientific(strconv.FormatFloat(v, 'f', 4, 64)) // FormatFloat sempre produz um decimal válido
	return n
}

// Tipos que o robô não conta ao cliente: quem dá a notícia é o advogado (cenário 32).
var tiposDeMerito = []string{"sentenca", "acordao"}

// Pendente é uma leitura lida e ainda não avisada.
type Pendente struct {
	LeituraID, MovimentacaoID pgtype.UUID
	Tipo, ResumoCliente       string
}

// ParaAvisar é o processo da movimentação e as leituras do mesmo dia a avisar juntas (cenário 34).
type ParaAvisar struct {
	ParaLer
	Tipo      string     // tipo da leitura desta movimentação
	Merito    bool       // sentença ou acórdão: vai ao advogado
	Pendentes []Pendente // vazio: esta já foi avisada ou não há o que avisar
}

// ParaCliente diz se o processo pode ser contado ao cliente: com cliente, ativo e sem segredo (cenário 30).
func (p ParaAvisar) ParaCliente() bool { return p.ContatoID.Valid && p.Ativo && !p.Segredo }

// NumeroFinal é o que a mensagem mostra ("processo final 1234").
func (p ParaAvisar) NumeroFinal() string { return NumeroFinal(p.NumeroCNJ) }

// Leituras são os ids das leituras pendentes, na ordem do dia; é o conjunto que a chave do envio cobre.
func (p ParaAvisar) Leituras() []pgtype.UUID {
	ids := make([]pgtype.UUID, 0, len(p.Pendentes))
	for _, l := range p.Pendentes {
		ids = append(ids, l.LeituraID)
	}
	return ids
}

// Resumos são os textos ao cliente das pendentes, na mesma ordem.
func (p ParaAvisar) Resumos() []string {
	rs := make([]string, 0, len(p.Pendentes))
	for _, l := range p.Pendentes {
		rs = append(rs, l.ResumoCliente)
	}
	return rs
}

// ComSo deixa só as leituras que esta tentativa marcou.
func (p ParaAvisar) ComSo(marcadas []pgtype.UUID) ParaAvisar {
	p.Pendentes = slices.DeleteFunc(slices.Clone(p.Pendentes), func(l Pendente) bool { return !slices.Contains(marcadas, l.LeituraID) })
	return p
}

// AvisoDaMovimentacao traz o que o Aviso precisa: a leitura desta movimentação e as outras do mesmo dia do processo,
// fora as de mérito. Esta já avisada (ou sem leitura lida) devolve Pendentes vazio.
func AvisoDaMovimentacao(ctx context.Context, b db.DBTX, tenant, mov pgtype.UUID) (ParaAvisar, error) {
	m, err := MovimentacaoParaLer(ctx, b, tenant, mov)
	if err != nil {
		return ParaAvisar{}, err
	}
	ls, err := db.New(b).LeiturasParaAvisar(ctx, db.LeiturasParaAvisarParams{TenantID: tenant, ProcessoID: m.ProcessoID})
	if err != nil {
		return ParaAvisar{}, fmt.Errorf("leituras para avisar: %w", err)
	}
	p := ParaAvisar{ParaLer: m}
	i := slices.IndexFunc(ls, func(l db.LeiturasParaAvisarRow) bool { return l.MovimentacaoID == mov })
	if i < 0 {
		return p, nil
	}
	p.Tipo = ls[i].Tipo.String
	if p.Merito = slices.Contains(tiposDeMerito, p.Tipo); p.Merito {
		return p, nil
	}
	for _, l := range ls {
		if l.DataMovimento.Time.Equal(m.Data) && !slices.Contains(tiposDeMerito, l.Tipo.String) {
			p.Pendentes = append(p.Pendentes, Pendente{LeituraID: l.ID, MovimentacaoID: l.MovimentacaoID, Tipo: l.Tipo.String, ResumoCliente: l.ResumoCliente.String})
		}
	}
	return p, nil
}

// MarcarAvisadas marca por update condicional e devolve só as que esta chamada marcou (cenário 35).
func MarcarAvisadas(ctx context.Context, b db.DBTX, tenant pgtype.UUID, leituras []pgtype.UUID) ([]pgtype.UUID, error) {
	ids, err := db.New(b).MarcarAvisadas(ctx, db.MarcarAvisadasParams{TenantID: tenant, Ids: leituras})
	if err != nil {
		return nil, fmt.Errorf("marcar avisadas: %w", err)
	}
	return ids, nil
}

// DesmarcarAvisadas devolve a marca das leituras cujo aviso não saiu.
func DesmarcarAvisadas(ctx context.Context, b db.DBTX, tenant pgtype.UUID, leituras []pgtype.UUID) error {
	if err := db.New(b).DesmarcarAvisadas(ctx, db.DesmarcarAvisadasParams{TenantID: tenant, Ids: leituras}); err != nil {
		return fmt.Errorf("desmarcar avisadas: %w", err)
	}
	return nil
}
