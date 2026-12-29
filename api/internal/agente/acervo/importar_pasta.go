package acervo

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// ImportarPastaDrive importa para o acervo os arquivos de uma pasta do Drive conectado, em segundo plano.
var ImportarPastaDrive = ia.Ferramenta{
	Nivel:     3,
	Nome:      "importar_pasta_drive",
	Descricao: "Importa e inventaria para o acervo os arquivos de uma pasta do Google Drive pelo link ou id da pasta; depois do aceite no cartão, roda em segundo plano e o resultado chega depois nesta conversa",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pasta"],"properties":{
		"pasta":{"type":"string","minLength":1,"maxLength":500,"description":"link ou id da pasta do Google Drive"}}}`),
}

// ComImportarPasta liga importar_pasta_drive, que enfileira no pool dado; quem importa é o job Importacao.
func (a *Agente) ComImportarPasta(pool *pgxpool.Pool) *Agente { a.pasta = pool; return a }

// chamarImportarPasta confere o link e põe a importação na fila.
func (a *Agente) chamarImportarPasta(ctx context.Context, c ia.Chamada, p equipe.Pedido) ia.Resultado {
	t := p.Quem.TenantID
	var e struct{ Pasta string }
	if json.Unmarshal(c.Entrada, &e) != nil {
		return equipe.Recusar(ctx, c.Nome, t, "Informe o link ou o id da pasta do Drive.")
	}
	id, ok := drive.ExtrairIDPasta(strings.TrimSpace(e.Pasta))
	if !ok {
		return equipe.Recusar(ctx, c.Nome, t, "Isso não é um link de pasta do Google Drive; peça o link da pasta.")
	}
	repetido, err := equipe.Enfileirar(ctx, a.pasta, c, ImportarPastaArgs{TenantID: t, PastaID: id, UsuarioID: p.Quem.UsuarioID})
	if err != nil {
		return equipe.Devolver(ctx, c.Nome, t, nil, err, "Não consegui começar a importação agora; diga isso à pessoa.")
	}
	if repetido {
		return ia.Resultado{Conteudo: "A importação desta pasta já está em andamento; o resultado chega nesta conversa quando terminar."}
	}
	return ia.Resultado{Conteudo: "Comecei a importar a pasta " + id + ". Diga isso à pessoa; o resultado chega nesta conversa quando terminar."}
}
