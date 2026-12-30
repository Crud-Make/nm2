package painel

import (
	"context"
	"maps"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/usuario"
)

const maxSemDono = 5 // quantos dos sem responsável a visão de uma pessoa mostra; o total deles sai inteiro

// ninguem é a pessoa de quem pede o que está sem responsável.
var ninguem = []string{"ninguém", "ninguem", "sem responsável", "sem responsavel"}

// escolherPessoa decide de quem é a lista. Conversa, processo e audiência todo papel vê inteiros na tela; tarefa de
// colega, só o admin (spec 097), então o atendente recebe as próprias.
func (l *leituraDaOperacao) escolherPessoa(assunto, dita string) error {
	pessoal := slices.Contains([]string{OperacaoAtrasadas, OperacaoPrioritarias, OperacaoParadas, OperacaoHoje}, assunto)
	eu := l.quem.UsuarioID
	switch dita = strings.ToLower(strings.TrimSpace(dita)); {
	case assunto == OperacaoResponsavel: // quem responde é a resposta, não o filtro
	case slices.Contains(ninguem, dita):
		l.soSemDono = true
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
	case l.soSemDono:
		return "só o que está sem responsável, do escritório todo"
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

// separarQuemSaiu fica com quem é da equipe e anota quem respondia pelo item e já saiu do escritório.
func separarQuemSaiu(l *leituraDaOperacao, link string, ids []pgtype.UUID) []pgtype.UUID {
	for _, id := range ids {
		if _, ok := l.nomes[id]; !ok && id.Valid && !slices.Contains(l.sairam[link], id) {
			l.sairam[link] = append(l.sairam[link], id)
		}
	}
	return l.ativos(ids)
}

// dizerQuemSaiu põe em cada item o nome de quem respondia por ele e saiu: "ninguém definido" sozinho esconde com quem estava (spec 117).
func dizerQuemSaiu(ctx context.Context, l *leituraDaOperacao) {
	if len(l.sairam) == 0 {
		return
	}
	l.tentar(ctx, "quem saiu do escritório", func(ctx context.Context) error {
		nomes, err := usuario.NomesDeUsuarios(ctx, l.Banco, l.quem.TenantID, slices.Concat(slices.Collect(maps.Values(l.sairam))...))
		for _, p := range l.out.Partes {
			for _, itens := range [][]ItemOperacao{p.Itens, p.SemDono} {
				for i := range itens {
					for _, id := range l.sairam[itens[i].Link] {
						if n := nomes[id]; n != "" {
							itens[i].QuemSaiu = append(itens[i].QuemSaiu, n)
						}
					}
				}
			}
		}
		return err
	})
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
