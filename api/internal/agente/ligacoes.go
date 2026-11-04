package agente

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/ligacao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas de leitura das ligações (spec 050, x-agente). O agente só lê e sugere: criar tarefa ou prazo a partir
// da promessa é da pessoa, na tela (spec 045).
const (
	ferramentaListarLigacoes    = "listar_ligacoes_do_contato"
	ferramentaVerParecerLigacao = "ver_parecer_ligacao"
	sugestaoSoPessoa            = "Você só sugere: a tarefa a partir do que foi prometido é a pessoa que aceita na tela."
)

var listarLigacoesDoContato = ia.Ferramenta{
	Nome: ferramentaListarLigacoes, Descricao: "Lista as ligações do contato com o estado e o resumo do parecer",
	Esquema: json.RawMessage(`{"type":"object","required":["contatoId"],"additionalProperties":false,` +
		`"properties":{"contatoId":{"type":"string","format":"uuid"}}}`),
}

var verParecerLigacao = ia.Ferramenta{
	Nome: ferramentaVerParecerLigacao,
	Descricao: "Lê o parecer da ligação (o que o cliente queria, o que foi prometido, próximos passos) para sugerir " +
		"uma tarefa que a pessoa aceita",
	Esquema: json.RawMessage(`{"type":"object","required":["id"],"additionalProperties":false,` +
		`"properties":{"id":{"type":"string","format":"uuid"}}}`),
}

// chamarLigacoes usa o tenant da conversa; só leitura, nada é gravado.
func (t *Turno) chamarLigacoes(ctx context.Context, e *execucao, c ia.Chamada) (ia.Resultado, error) {
	if t.Ligacoes == nil {
		return recusa("Ligações indisponíveis agora."), nil
	}
	var in struct{ ID, ContatoID string }
	var id pgtype.UUID
	if c.Nome == ferramentaListarLigacoes {
		if json.Unmarshal(c.Entrada, &in) != nil || id.Scan(in.ContatoID) != nil {
			return recusa("Contato não encontrado."), nil
		}
		itens, err := t.Ligacoes.Listar(ctx, e.tenant, id)
		return resultadoLigacao(ctx, map[string]any{"itens": itens}, err)
	}
	if json.Unmarshal(c.Entrada, &in) != nil || id.Scan(in.ID) != nil {
		return recusa("Ligação não encontrada."), nil
	}
	d, err := t.Ligacoes.Ver(ctx, e.tenant, id)
	d.Transcricao = "" // o agente lê o parecer; a transcrição inteira fica na tela
	return resultadoLigacao(ctx, map[string]any{"ligacao": d, "regra": sugestaoSoPessoa}, err)
}

func resultadoLigacao(ctx context.Context, v any, err error) (ia.Resultado, error) {
	if errors.Is(err, ligacao.ErrNaoEncontrado) {
		return recusa("Não encontrado."), nil
	}
	if err != nil {
		slog.WarnContext(ctx, "agente: ler ligação", "erro", err)
		return recusa("Não deu para ler as ligações agora."), nil
	}
	return emJSON(v)
}
