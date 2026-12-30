package painel

import (
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// escolherPessoa decide de quem é a lista. Conversa, processo e audiência todo papel vê inteiros na tela; tarefa de
// colega, só o admin (spec 097), então o atendente recebe as próprias.
func (l *leituraDaOperacao) escolherPessoa(assunto, dita string) error {
	pessoal := slices.Contains([]string{OperacaoAtrasadas, OperacaoPrioritarias, OperacaoParadas, OperacaoHoje}, assunto)
	eu := l.quem.UsuarioID
	switch dita = strings.ToLower(strings.TrimSpace(dita)); {
	case assunto == OperacaoResponsavel: // quem responde é a resposta, não o filtro
	case dita == "eu", dita == "" && assunto == OperacaoHoje && len(l.termo) == 0: // o dia de um cliente não é só de quem pergunta
		l.pessoa = eu
	case dita == "", dita == "todos":
		if pessoal && !l.admin() {
			l.pessoa = eu
		}
	default:
		achada, err := l.acharPessoa(dita)
		if err != nil {
			return err
		}
		if (pessoal || assunto == OperacaoRiscos) && !l.admin() && achada != eu {
			return RecusaDaOperacao("As pendências dos colegas só a administração vê; ofereça as de quem perguntou.")
		}
		l.pessoa = achada
	}
	l.out.Visao = l.visao(assunto)
	return nil
}

func (l *leituraDaOperacao) acharPessoa(nome string) (pgtype.UUID, error) {
	switch achadas := usuario.PorNome(l.equipe, nome); len(achadas) {
	case 0:
		return pgtype.UUID{}, RecusaDaOperacao("Não achei essa pessoa na equipe. A equipe é: " + nomesDasPessoas(l.equipe) + ".")
	case 1:
		return achadas[0].ID, nil
	default:
		return pgtype.UUID{}, RecusaDaOperacao("Mais de uma pessoa tem esse nome; pergunte qual: " + nomesDasPessoas(achadas) + ".")
	}
}

func (l *leituraDaOperacao) visao(assunto string) string {
	switch {
	case l.pessoa == l.quem.UsuarioID:
		return "só o que é de quem perguntou"
	case l.pessoa.Valid:
		return "só o que é de " + l.nomes[l.pessoa]
	case assunto == OperacaoRiscos && !l.admin():
		return "o escritório todo, menos as tarefas dos colegas e a carga da equipe, que só a administração vê"
	}
	return "o escritório todo"
}

func nomesDasPessoas(ps []usuario.Pessoa) string {
	nomes := make([]string, len(ps))
	for i, p := range ps {
		nomes[i] = p.Nome
	}
	return strings.Join(nomes, ", ")
}

// ativos tira quem saiu da equipe: tarefa de quem saiu não tem quem responda.
func (l *leituraDaOperacao) ativos(ids []pgtype.UUID) []pgtype.UUID {
	var out []pgtype.UUID
	for _, id := range ids {
		if _, ok := l.nomes[id]; ok && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out
}

func (l *leituraDaOperacao) nomesOuNinguem(ids []pgtype.UUID) []string {
	if len(ids) == 0 && l.semDonos {
		return []string{"responsável não lido"}
	}
	if len(ids) == 0 {
		return []string{ninguemDefinido}
	}
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = l.nomes[id]
	}
	slices.Sort(out)
	return out
}

func (l *leituraDaOperacao) nomesDe(ids []pgtype.UUID) string {
	return strings.Join(l.nomesOuNinguem(ids), ", ")
}

// idDe lê o id que o módulo dono devolve em texto; vazio é o id nulo.
func idDe(s string) pgtype.UUID {
	var id pgtype.UUID
	_ = id.Scan(s) // texto que não é uuid fica nulo
	return id
}
