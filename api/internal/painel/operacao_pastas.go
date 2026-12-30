package painel

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
)

// verPendencias lê as pastas do escritório inteiro para todo papel, como a tela da Controladoria (spec 115, item 15).
func (l *leituraDaOperacao) verPendencias(ctx context.Context) {
	l.tentar(ctx, "pendências das pastas", func(ctx context.Context) error {
		ps, err := controladoria.PendenciasDasPastas(ctx, l.Banco, l.quem.TenantID, pgtype.UUID{})
		if err != nil {
			return err
		}
		itens := make([]ItemOperacao, len(ps))
		for i, p := range ps {
			itens[i] = operacaoDaPasta(itemDaPendencia(p), l.agora, p.AdvogadoID, p.EstagiarioID)
		}
		l.juntar("pendências das pastas", "pendência não resolvida de pasta não arquivada, da mais antiga para a mais nova", itens, maxItensOperacao)
		return nil
	})
}

// verDocumentos conta pastas, não documentos: cada pasta aparece uma vez, com o que falta nela.
func (l *leituraDaOperacao) verDocumentos(ctx context.Context) {
	l.tentar(ctx, leituraDocumentos, func(ctx context.Context) error {
		ds, err := controladoria.DocumentosFaltando(ctx, l.Banco, l.quem.TenantID, pgtype.UUID{})
		if err != nil {
			return err
		}
		itens := make([]ItemOperacao, len(ds))
		for i, d := range ds {
			itens[i] = operacaoDaPasta(itemDosDocumentos(d), l.agora, d.AdvogadoID, d.EstagiarioID)
		}
		l.juntar("pastas com documento faltando", "pasta não arquivada com item do barema pendente, contada uma vez, da falta mais antiga para a mais nova",
			itens, maxItensOperacao)
		return nil
	})
}

func operacaoDaPasta(p ItemPendente, agora time.Time, donos ...pgtype.UUID) ItemOperacao {
	return ItemOperacao{Nome: p.Titulo, Cliente: p.ClienteNome, Motivos: []string{p.Detalhe}, tipos: []string{p.Detalhe},
		Quando: "desde " + p.criado.In(fusoSP).Format(formatoDia), Tempo: haQuanto(agora, p.criado), Link: p.Destino, donos: donos, ordem: p.criado,
		achar: strings.Join(p.Faltando, " ")} // o título só diz os primeiros documentos
}
