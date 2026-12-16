package processo

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// resumoMaximoDoEmail é o tamanho do corpo que vai para a movimentação (Thiago, 16/12/2026).
const resumoMaximoDoEmail = 500

// MovimentacaoDoEmail é a movimentação que um e-mail da caixa principal gerou num processo.
type MovimentacaoDoEmail struct {
	ID, Processo pgtype.UUID
	CNJ          string
}

// ExtrairCNJs devolve todos os números CNJ válidos do texto (com e sem máscara), em 20 dígitos e sem repetir.
func ExtrairCNJs(texto string) []string {
	var cnjs []string
	visto := map[string]bool{}
	for _, achado := range padraoCNJ.FindAllString(texto, -1) {
		n := strings.NewReplacer("-", "", ".", "").Replace(achado)
		if digitoValido(n) && !visto[n] {
			visto[n] = true
			cnjs = append(cnjs, n)
		}
	}
	return cnjs
}

// MovimentacoesDoEmail lança, em cada processo do tenant citado no e-mail, uma movimentação de origem e-mail com o
// assunto e o resumo do corpo; a chave é o id do Gmail mais o processo, então a leitura repetida não duplica. O
// Leitor entra na fila junto (prazo ou pendência). CNJ que não está no sistema volta em semProcesso.
func (m *Modulo) MovimentacoesDoEmail(ctx context.Context, tenant pgtype.UUID, e microsoft.Email) (criadas []MovimentacaoDoEmail, semProcesso []string, err error) {
	texto := ResumoDoEmail(e.Texto)
	for _, cnj := range ExtrairCNJs(e.Assunto + "\n" + e.Texto) {
		p, err := ProcessoPorCNJ(ctx, m.pool, tenant, cnj)
		if errors.Is(err, ErrNaoEncontrada) {
			semProcesso = append(semProcesso, cnj)
			continue
		}
		if err != nil {
			return criadas, semProcesso, err
		}
		var id pgtype.UUID
		err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
			q := db.New(tx)
			recebido := pgtype.Timestamptz{Time: e.RecebidoEm, Valid: true}
			repetida, err := q.MovimentacaoEmailRepetida(ctx, db.MovimentacaoEmailRepetidaParams{
				TenantID: tenant, ProcessoID: p, Remetente: e.Remetente, Assunto: e.Assunto, RecebidoEm: recebido})
			if err != nil || repetida {
				return err // repetida: a caixa de movimentações já gravou este e-mail
			}
			id, err = q.GravarMovimentacaoEmail(ctx, db.GravarMovimentacaoEmailParams{TenantID: tenant, ProcessoID: p,
				EmailIDExterno: e.ID + ":" + p.String(), Remetente: e.Remetente, Assunto: e.Assunto, Texto: texto, RecebidoEm: recebido})
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			if err != nil {
				return err
			}
			return novaMovimentacao(ctx, tx, m.fila, tenant, p, id)
		})
		if err != nil {
			return criadas, semProcesso, fmt.Errorf("movimentação do e-mail: %w", err)
		}
		if id.Valid {
			criadas = append(criadas, MovimentacaoDoEmail{ID: id, Processo: p, CNJ: cnj})
		}
	}
	return criadas, semProcesso, nil
}

// ResumoDoEmail corta o corpo na assinatura (ou na citação da resposta) e limita a 500 caracteres.
func ResumoDoEmail(corpo string) string {
	var linhas []string
	for l := range strings.SplitSeq(corpo, "\n") {
		t := strings.ToLower(strings.TrimSpace(l))
		if t == "--" || strings.HasPrefix(t, "att") || strings.HasPrefix(t, "atenciosamente") || strings.HasPrefix(t, "abraço") ||
			strings.HasPrefix(t, "enviado do meu") || strings.HasPrefix(t, "sent from") || strings.HasPrefix(t, ">") ||
			(strings.HasPrefix(t, "em ") && strings.HasSuffix(t, "escreveu:")) {
			break
		}
		linhas = append(linhas, l)
	}
	s := strings.Join(strings.Fields(strings.Join(linhas, " ")), " ")
	if r := []rune(s); len(r) > resumoMaximoDoEmail {
		return string(r[:resumoMaximoDoEmail])
	}
	return s
}
