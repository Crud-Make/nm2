package financeiro

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
	"github.com/Crud-Make/nm2/back/internal/midia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// ler manda uma imagem ao modelo. Imagem que não abre, formato que o provedor não lê e recusa do provedor viram
// 'falha' (marcada, para não tentar para sempre, como o 400 do NM ONE); chave e provedor fora do ar param a rodada.
func (w *LeitorDeComprovantes) ler(ctx context.Context, img db.ImagensParaLerRow) (leitura, error) {
	dados, err := w.ia.Arquivos.Ler(img.TenantID, img.MidiaID, maximoImagem)
	if err != nil && !errors.Is(err, os.ErrNotExist) && !errors.Is(err, midia.ErrArquivoGrande) {
		slog.WarnContext(ctx, "financeiro: disco da mídia falhou; ler-comprovantes volta na próxima rodada", "erro", err)
		return leitura{}, errParar
	}
	if err != nil || !ia.ImagemAceita(img.Mime, len(dados)) {
		slog.WarnContext(ctx, "financeiro: imagem sem leitura", "tenant_id", img.TenantID.String(), "mime", img.Mime, "erro", err)
		return leitura{resultado: lidaFalha}, nil
	}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoLeitura)
	defer cancelar()
	r, err := w.ia.Modelo.Conversar(ctxIA, ia.Pedido{
		Modelo: ia.ModeloRapido, Estavel: instrucaoComprovante, MaxTokens: maxTokensComprovante,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Imagens: []ia.Imagem{{Tipo: img.Mime, Dados: dados}},
			Texto: "Mensagem recebida em " + img.EnviadaEm.Time.Format(formatoData) + "."}},
	})
	w.ia.Somar(context.WithoutCancel(ctx), img.TenantID, r.Uso.CustoCentavos)
	switch {
	case errors.Is(err, ia.ErrChaveRecusada):
		slog.WarnContext(ctx, "financeiro: chave da IA recusada; ler-comprovantes volta na próxima rodada")
		return leitura{}, errParar
	case errors.Is(err, ia.ErrIndisponivel):
		slog.WarnContext(ctx, "financeiro: provedor de IA fora do ar; ler-comprovantes volta na próxima rodada")
		return leitura{}, errParar
	case ctx.Err() != nil:
		return leitura{}, fmt.Errorf("ler comprovante: %w", ctx.Err())
	case err != nil:
		slog.WarnContext(ctx, "financeiro: imagem recusada pelo provedor", "tenant_id", img.TenantID.String(), "erro", err)
		return leitura{resultado: lidaFalha}, nil
	}
	l, ok := lerResposta(r.Texto)
	if !ok {
		slog.WarnContext(ctx, "financeiro: resposta do comprovante fora do formato", "tenant_id", img.TenantID.String())
		return leitura{resultado: lidaFalha}, nil
	}
	return l, nil
}
