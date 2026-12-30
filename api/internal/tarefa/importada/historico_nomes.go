package importada

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// O histórico guarda ids, porque o nome muda; quem lê a resposta do Caco quer o nome (spec 115, item 14c).

// rotulos são os nomes que a tela dá aos campos (web/src/features/clicknm/componentes/atividade/historico.ts), sem o artigo.
var rotulos = map[string]string{
	"descricao": "nome", campoDescricaoRica: "descrição", "statusId": "status", "status": "andamento", "listaId": "lista",
	"tarefaPaiId": "tarefa de cima", "tipoId": "tipo", "tipo": "tipo", "prioridade": "prioridade", "prazo": "prazo",
	"inicio": "data de início", "prazoComHora": "hora do prazo", "arquivadaEm": "arquivamento", "responsaveis": "responsável",
	"observadores": "observador", "tags": "tag", "estimativaMin": "estimativa", "duracaoMin": "duração", "pontos": "pontos",
	"recorrencia": "recorrência", "precisaAjuda": "pedido de ajuda", "contatoId": "cliente", "linkReuniao": "link da reunião",
	"esperaPor": "espera por", "bloqueia": "bloqueia", "relacionadas": "relacionada a", "tempo": "tempo lançado",
}

const (
	campoDescricaoRica = "descricaoRica"
	pessoaRemovida     = "pessoa removida"
)

// removidos são os campos, da tarefa e por tipo do personalizado, que guardam id, com o que se diz do que já não existe.
var removidos = map[string]string{
	"statusId": "status removido", "listaId": "lista removida", "tipoId": "tipo removido", "tarefaPaiId": "tarefa removida",
	"responsaveis": pessoaRemovida, "observadores": pessoaRemovida, "tags": "tag removida",
	tarefa.TipoCampoListaSuspensa: "opção removida", tarefa.TipoCampoEtiquetas: "opção removida",
	tarefa.TipoCampoPessoas: pessoaRemovida, tarefa.TipoCampoVotacao: pessoaRemovida,
	tarefa.TipoCampoArquivos: "arquivo removido", tarefa.TipoCampoRelacao: "tarefa removida",
}

// nomesDoHistorico são os nomes dos ids das mudanças; o que não está aqui foi apagado ou é de outro escritório.
type nomesDoHistorico struct {
	pessoas map[pgtype.UUID]string
	outros  map[pgtype.UUID]db.NomesDoHistoricoRow
}

var idGravado = regexp.MustCompile(`[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}`)

// nomesDasMudancas lê os nomes em duas consultas, seja qual for o número de linhas. Vem depois da mascararHistorico: o id da
// tarefa e da lista que a pessoa não vê já saiu da linha.
func nomesDasMudancas(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, hs []db.HistoricoRecenteRow) (nomesDoHistorico, error) {
	n := nomesDoHistorico{outros: map[pgtype.UUID]db.NomesDoHistoricoRow{}}
	var ids []pgtype.UUID
	for _, h := range hs {
		if h.Campo == campoDescricaoRica {
			continue // são os ids dos blocos, que não saem
		}
		for _, s := range idGravado.FindAllString(h.Campo+" "+h.Antes+" "+h.Depois, -1) {
			var id pgtype.UUID
			if id.Scan(s) == nil {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return n, nil
	}
	var err error
	if n.pessoas, err = usuario.NomesDeUsuarios(ctx, pool, tenant, ids); err != nil {
		return n, err
	}
	ls, err := db.New(pool).NomesDoHistorico(ctx, db.NomesDoHistoricoParams{TenantID: tenant, Ids: ids})
	if err != nil {
		return n, fmt.Errorf("nomes do histórico: %w", err)
	}
	for _, l := range ls {
		n.outros[l.ID] = l
	}
	return n, nil
}

// campoMudado é o campo de uma mudança: o rótulo, o tipo do valor (o nome do campo ou o tipo do personalizado) e a config
// do personalizado; com semValor, só se diz que mudou.
type campoMudado struct {
	rotulo, tipo string
	config       tarefa.ConfigCampo
	semValor     bool
}

func (n nomesDoHistorico) campo(nome string) campoMudado {
	s, personalizado := strings.CutPrefix(nome, tarefa.PrefixoCampo)
	if !personalizado {
		return campoMudado{rotulo: cmp.Or(rotulos[nome], nome), tipo: nome, semValor: nome == "recorrencia" || nome == "contatoId"}
	}
	var id pgtype.UUID
	l := db.NomesDoHistoricoRow{}
	if id.Scan(s) == nil {
		l = n.outros[id]
	}
	c := campoMudado{rotulo: "campo " + conhecimento.MascararCredenciais(l.Nome), tipo: l.Tipo}
	if l.Tipo == "" || json.Unmarshal(l.Config, &c.config) != nil {
		return campoMudado{rotulo: "campo removido", semValor: true}
	}
	// "Senha do INSS": é o nome que diz que o valor inteiro é segredo
	c.semValor = segredo.NomeDeCredencial(l.Nome)
	return c
}

// frase diz a mudança como a tela: "status: Em andamento → Concluído", "responsável: entrou Ana Souza".
func (n nomesDoHistorico) frase(l db.HistoricoRecenteRow) string {
	c := n.campo(l.Campo)
	inicio := c.rotulo + ": "
	if c.semValor {
		return inicio + "mudou"
	}
	seguro := func(s string) string { // mascara com o rótulo junto, que pode ser o que diz que o valor é credencial
		return strings.TrimPrefix(conhecimento.MascararCredenciais(inicio+s), inicio)
	}
	antes, depois := valorGravado(l.Campo, l.Antes), valorGravado(l.Campo, l.Depois)
	eram, listaAntes := antes.([]any)
	sao, listaDepois := depois.([]any)
	if listaAntes || listaDepois {
		return inicio + seguro(n.trocas(c, eram, sao))
	}
	return inicio + seguro(n.valor(c, antes)) + " → " + seguro(n.valor(c, depois))
}

// trocas diz o que mudou na lista: quem ou o que entrou e saiu.
func (n nomesDoHistorico) trocas(c campoMudado, eram, sao []any) string {
	so := func(verbo string, de, fora []any) string {
		var nomes []string
		for _, v := range de {
			if !slices.ContainsFunc(fora, func(o any) bool { return reflect.DeepEqual(o, v) }) {
				nomes = append(nomes, n.valor(c, v))
			}
		}
		if len(nomes) == 0 {
			return ""
		}
		return verbo + " " + strings.Join(nomes, ", ")
	}
	entrou, saiu := so("entrou", sao, eram), so("saiu", eram, sao)
	if entrou != "" && saiu != "" {
		return entrou + "; " + saiu
	}
	return cmp.Or(entrou, saiu, "mudou")
}
