package main

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// acervoDeQuem põe no ctx de toda ferramenta do acervo o que quem pede vê (spec 092, regra 1): as portas que só recebem
// o tenant (buscar_arquivos_drive, listar_pasta_drive, validar_fragmentos) filtram por estas marcas.
type acervoDeQuem struct{ *acervo.Agente }

func comVisao(ctx context.Context, quem sessao.Identidade) context.Context {
	ctx = context.WithValue(ctx, chaveLeitor{}, quem)
	if quem.Papel == sessao.Admin {
		return conhecimento.ComDirecao(ctx)
	}
	return conhecimento.ComAreas(ctx, quem.Areas)
}

// ResponderEquipe é o do acervo com a visão de quem pergunta.
func (a acervoDeQuem) ResponderEquipe(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	return a.Agente.ResponderEquipe(comVisao(ctx, p.Quem), p)
}

// Antecipar é o do acervo com a visão de quem pergunta também na resposta.
func (a acervoDeQuem) Antecipar(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, pergunta string) func(context.Context, equipe.Pedido) (equipe.Resposta, error) {
	responder := a.Agente.Antecipar(comVisao(ctx, quem), quem, pasta, pergunta)
	return func(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
		return responder(comVisao(ctx, p.Quem), p)
	}
}

// ExecutarLeitura é a da voz ao vivo com a visão de quem fala.
func (a acervoDeQuem) ExecutarLeitura(ctx context.Context, quem sessao.Identidade, nome string, entrada json.RawMessage) (ia.Resultado, bool) {
	return a.Agente.ExecutarLeitura(comVisao(ctx, quem), quem, nome, entrada)
}

// BuscarPorVoz é a busca da voz ao vivo com a visão de quem fala.
func (a acervoDeQuem) BuscarPorVoz(ctx context.Context, quem sessao.Identidade, pergunta string) (string, error) {
	return a.Agente.BuscarPorVoz(comVisao(ctx, quem), quem, pergunta)
}
