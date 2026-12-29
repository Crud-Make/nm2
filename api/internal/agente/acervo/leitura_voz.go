package acervo

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FerramentasDeLeitura são as do Drive que a voz ao vivo também usa (spec 081): só leitura, nada de importar.
var FerramentasDeLeitura = []ia.Ferramenta{EstadoDrive, BuscarArquivosDrive, ListarPastaDrive, LerDocumento}

// ExecutarLeitura roda uma ferramenta de leitura do Drive fora do laço do modelo; tratada=false se não for dela ou se o
// Drive não estiver ligado.
func (a *Agente) ExecutarLeitura(ctx context.Context, quem sessao.Identidade, nome string, entrada json.RawMessage) (r ia.Resultado, tratada bool) {
	if nome == ImportarPastaDrive.Nome {
		return r, false
	}
	r, _, tratada = a.chamarDoDrive(ctx, ia.Chamada{Nome: nome, Entrada: entrada}, equipe.Pedido{Quem: quem})
	return r, tratada
}

// trechosNaVoz: poucos trechos, a fala volta rápido.
const trechosNaVoz = 6

// BuscarPorVoz é a consultar_acervo da voz ao vivo, sem o modelo: a visão, a máscara de credencial, o delimitador e o
// registro do chat, em texto curto.
func (a *Agente) BuscarPorVoz(ctx context.Context, quem sessao.Identidade, pergunta string) (string, error) {
	ts, aviso, err := a.buscarMaterial(ctx, quem, pgtype.UUID{}, "", pergunta)
	ts = ts[:min(len(ts), trechosNaVoz)]
	equipe.Registrar(ctx, ConsultarAcervo.Nome, ts, err)
	if err != nil {
		return "", fmt.Errorf("buscar no acervo pela voz: %w", err)
	}
	if len(ts) == 0 {
		return strings.TrimSpace("Nada encontrado no acervo. " + aviso), nil
	}
	var b strings.Builder
	for _, t := range ts {
		rotulo := t.Fonte
		if t.Situacao != "" {
			rotulo += " · " + t.Situacao
		}
		fmt.Fprintf(&b, "[%s] %s\n", rotulo, t.Conteudo)
	}
	return strings.TrimSpace(delimitar(ctx, ts, b.String()) + "\n" + aviso), nil
}
