package formulario

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Pergunta Pessoas (spec 055-F2): a resposta é um ou mais ids da equipe ativa do tenant do formulário, conferidos no
// envio; id de outro tenant, inativo ou inexistente é 422 com o id da pergunta.

const tituloPessoaForaDaEquipe = "Pessoa fora da equipe"

func temPerguntaPessoas(ps []PerguntaFormulario) bool {
	return slices.ContainsFunc(ps, func(p PerguntaFormulario) bool { return p.Tipo == perguntaPessoas })
}

// equipeDoFormulario é a equipe ativa do tenant, por nome; sem pergunta pessoas, nem vai ao banco.
func equipeDoFormulario(ctx context.Context, b tarefa.Banco, f formularioPublicado) ([]tarefa.Responsavel, error) {
	if !temPerguntaPessoas(f.perguntas) {
		return nil, nil
	}
	ls, err := db.New(b).EquipeAtivaComNome(ctx, f.tenant)
	if err != nil {
		return nil, fmt.Errorf("equipe do formulário: %w", err)
	}
	saida := make([]tarefa.Responsavel, len(ls))
	for i, l := range ls {
		saida[i] = tarefa.Responsavel{ID: l.ID.String(), Nome: l.Nome}
	}
	return saida, nil
}

// porID é a equipe como mapa de id para nome.
func porID(equipe []tarefa.Responsavel) map[string]string {
	m := make(map[string]string, len(equipe))
	for _, p := range equipe {
		m[p.ID] = p.Nome
	}
	return m
}

// lerPessoas aceita um id ou a lista deles; sem varias, só um. Cada id é da equipe e não se repete.
func lerPessoas(p PerguntaFormulario, bruto json.RawMessage, equipe map[string]string) (resposta, string) {
	var ids []string
	if json.Unmarshal(bruto, &ids) != nil {
		var um string
		if json.Unmarshal(bruto, &um) != nil {
			return resposta{}, tituloRespostaInvalida
		}
		ids = []string{um}
	}
	if len(ids) > 50 || (!p.Varias && len(ids) > 1) {
		return resposta{}, tituloRespostaInvalida
	}
	r := resposta{pessoas: make([]tarefa.Responsavel, 0, len(ids))}
	for _, s := range ids {
		var id pgtype.UUID
		if id.Scan(s) != nil || slices.ContainsFunc(r.pessoas, func(x tarefa.Responsavel) bool { return x.ID == id.String() }) {
			return resposta{}, tituloRespostaInvalida
		}
		nome, ok := equipe[id.String()]
		if !ok {
			return resposta{}, tituloPessoaForaDaEquipe
		}
		r.pessoas = append(r.pessoas, tarefa.Responsavel{ID: id.String(), Nome: nome})
	}
	return r, ""
}

// nomesDaEquipe é o Nomes do campo tipo pessoas no envio: só quem está na equipe ativa lida no envio.
func nomesDaEquipe(equipe map[string]string) tarefa.Nomes {
	return func(_ context.Context, _ pgtype.UUID, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
		saida := map[pgtype.UUID]string{}
		for _, id := range ids {
			if nome, ok := equipe[id.String()]; ok {
				saida[id] = nome
			}
		}
		return saida, nil
	}
}
