package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
)

// Conferência do título do cabeçalho "[Tarefa <id>] <título>" com o da tarefa importada do ClickUp (spec 091, 2ª
// rodada): o JSON do ClickUp é o gabarito, sem depender do formato do Markdown. A importação grava o nome da tarefa em
// tarefas.descricao (tarefa/clicknm_importar_tarefas.go:185, nomeDaTarefa); o mapa importacoes_mapa (0138) leva o ID do
// ClickUp à tarefa. Leitura cruzada só leitura, como linksDasTarefas.

const (
	tituloNoNMMaximo        = 500 // tarefas.descricao (0075_cria_tarefas.sql:12)
	tituloDoCabecalhoMaximo = 200 // tituloMaximo de conhecimento/trechos_tarefas.go: o cabeçalho é cortado aí
)

var (
	linkMarkdown   = regexp.MustCompile(`\[([^\]]*)\]\([^)]*\)`)
	vazioNoTitulo  = regexp.MustCompile(`\(\s*\)|\[\s*\]`)
	marcasDoTitulo = strings.NewReplacer("#", "", "*", "", "_", "", `\`, "", "`", "")
)

// tarefaLigadaNoNM é a tarefa importada no NM com o mesmo ID do ClickUp.
type tarefaLigadaNoNM struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
	Link   string `json:"link"`
}

// tarefasImportadas devolve, por ID do ClickUp, a tarefa importada no NM que ainda existe, com o título mascarado.
func tarefasImportadas(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, ids []string) (map[string]tarefaLigadaNoNM, error) {
	ts := map[string]tarefaLigadaNoNM{}
	if len(ids) == 0 {
		return ts, nil
	}
	rows, err := pool.Query(ctx, `SELECT m.id_externo, t.id::text, t.descricao FROM importacoes_mapa m
		JOIN tarefas t ON t.tenant_id = m.tenant_id AND t.id = m.id_interno
		WHERE m.tenant_id = $1 AND m.fonte = 'clickup' AND m.tipo = 'tarefa' AND m.id_externo = ANY($2)`, tenant, ids)
	if err != nil {
		return nil, fmt.Errorf("tarefas importadas: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var externo, id, titulo string
		if err := rows.Scan(&externo, &id, &titulo); err != nil {
			return nil, fmt.Errorf("tarefas importadas: %w", err)
		}
		ts[externo] = tarefaLigadaNoNM{ID: id, Titulo: conhecimento.LinhaSegura(titulo, tituloNoNMMaximo), Link: linkDaTarefa(id)}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("tarefas importadas: %w", err)
	}
	return ts, nil
}

// cabecalhoGravado é a primeira linha distinta de uma tarefa numa fonte, com a primeira parte em que aparece e o
// título da tarefa importada (nulo sem tarefa no NM).
type cabecalhoGravado struct {
	tarefa, fonte, linha string
	parte                int
	importado            pgtype.Text
}

// conferirTitulos confere o título do cabeçalho de cada tarefa dos trechos ativos do escritório com o da tarefa
// importada; cada título diferente, por fonte, vira um problema titulo_diferente na primeira parte em que aparece.
func conferirTitulos(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) (conhecimento.ConferenciaDeTitulos, []conhecimento.ProblemaFragmento, error) {
	var c conhecimento.ConferenciaDeTitulos
	cs, err := cabecalhosGravados(ctx, pool, tenant)
	if err != nil {
		return c, nil, err
	}
	var ps []conhecimento.ProblemaFragmento
	for i, cab := range cs {
		nova := i == 0 || cs[i-1].tarefa != cab.tarefa
		switch {
		case !cab.importado.Valid && nova:
			c.SemTarefaNoNM++
		case nova:
			c.Conferidos++
		}
		if !cab.importado.Valid {
			continue
		}
		if p, ok := tituloDiferente(cab); ok {
			if len(ps) == 0 || ps[len(ps)-1].Tarefa != cab.tarefa {
				c.Diferentes++
			}
			ps = append(ps, p)
		}
	}
	return c, ps, nil
}

// cabecalhosGravados lê, por tarefa e fonte, cada primeira linha distinta dos trechos ativos, na ordem da tarefa.
func cabecalhosGravados(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID) ([]cabecalhoGravado, error) {
	rows, err := pool.Query(ctx, `SELECT t.tarefa_id, f.nome, split_part(t.conteudo, E'\n', 1), min(t.posicao)::integer + 1, ta.descricao
		FROM trechos_conhecimento t
		JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
		LEFT JOIN importacoes_mapa m ON m.tenant_id = t.tenant_id AND m.fonte = 'clickup' AND m.tipo = 'tarefa'
			AND m.id_externo = t.tarefa_id
		LEFT JOIN tarefas ta ON ta.tenant_id = m.tenant_id AND ta.id = m.id_interno
		WHERE t.tenant_id = $1 AND t.tarefa_id IS NOT NULL AND f.estado <> 'arquivada'
		GROUP BY t.tarefa_id, f.nome, split_part(t.conteudo, E'\n', 1), ta.descricao
		ORDER BY t.tarefa_id, f.nome, 4`, tenant)
	if err != nil {
		return nil, fmt.Errorf("cabeçalhos das tarefas: %w", err)
	}
	defer rows.Close()
	var cs []cabecalhoGravado
	for rows.Next() {
		var c cabecalhoGravado
		if err := rows.Scan(&c.tarefa, &c.fonte, &c.linha, &c.parte, &c.importado); err != nil {
			return nil, fmt.Errorf("cabeçalhos das tarefas: %w", err)
		}
		cs = append(cs, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("cabeçalhos das tarefas: %w", err)
	}
	return cs, nil
}

// tituloDiferente monta o problema quando o título do cabeçalho não é o da tarefa importada.
func tituloDiferente(c cabecalhoGravado) (conhecimento.ProblemaFragmento, bool) {
	noTrecho := conhecimento.TituloDoCabecalho(c.linha)
	esperado := conhecimento.LinhaSegura(c.importado.String, tituloNoNMMaximo)
	if mesmoTitulo(noTrecho, esperado, c.tarefa) {
		return conhecimento.ProblemaFragmento{}, false
	}
	return conhecimento.ProblemaFragmento{Fonte: c.fonte, Parte: c.parte, Tarefa: c.tarefa,
		Tipo: conhecimento.ProblemaTituloDiferente, TituloEsperado: esperado, TituloNoTrecho: noTrecho}, true
}

// mesmoTitulo compara os dois normalizados; o cabeçalho que chegou ao corte de 200 caracteres vale como começo do
// título importado.
func mesmoTitulo(noTrecho, esperado, id string) bool {
	a, b := tituloComparavel(noTrecho, id), tituloComparavel(esperado, id)
	if utf8.RuneCountInString(noTrecho) >= tituloDoCabecalhoMaximo {
		return a != "" && strings.HasPrefix(b, a)
	}
	return a == b
}

// tituloComparavel tira do título o que o Markdown e o detector põem nele: o link (fica o texto), o próprio ID (com o
// rótulo "ID:" ou o endereço do ClickUp), # * _ \ e crase, () e [] vazios e o separador que sobra na ponta ao tirar o
// ID ("Título — ID: x"); minúsculas e espaços colapsados.
func tituloComparavel(titulo, id string) string {
	proprio := regexp.MustCompile("(?i:(?:https?://)?app\\.clickup\\.com/t/(?:\\d+/)?|\\bid\\b[\\s*:]*`?)?\\b" +
		regexp.QuoteMeta(id) + `\b`)
	t := marcasDoTitulo.Replace(proprio.ReplaceAllString(linkMarkdown.ReplaceAllString(titulo, "$1"), ""))
	for vazioNoTitulo.MatchString(t) {
		t = vazioNoTitulo.ReplaceAllString(t, "")
	}
	return strings.ToLower(strings.Trim(strings.Join(strings.Fields(t), " "), " -–—·:|"))
}

// raioXComTarefa é o raio-X do acervo mais a tarefa importada no NM com o mesmo ID (ausente sem importação).
type raioXComTarefa struct {
	conhecimento.RaioXTarefa
	TarefaNoNM *tarefaLigadaNoNM `json:"tarefaLigadaNoNM,omitempty"`
}

// raioXDaTarefa é o raio-X com a tarefa do NM e o titulo_diferente de cada título distinto, por fonte, dos trechos dela.
func raioXDaTarefa(ctx context.Context, pool *pgxpool.Pool, base *conhecimento.Servico, tenant pgtype.UUID, tarefa string) (raioXComTarefa, error) {
	r, err := base.RaioXDaTarefa(ctx, tenant, tarefa)
	if err != nil {
		return raioXComTarefa{}, err
	}
	ts, err := tarefasImportadas(ctx, pool, tenant, []string{tarefa})
	if err != nil {
		return raioXComTarefa{}, err
	}
	x := raioXComTarefa{RaioXTarefa: r}
	t, ok := ts[tarefa]
	if !ok {
		return x, nil
	}
	x.TarefaNoNM = &t
	vistos := map[string]bool{}
	for _, f := range r.Trechos {
		if chave := f.Fonte + "\x00" + f.Titulo; !vistos[chave] && !mesmoTitulo(f.Titulo, t.Titulo, tarefa) {
			vistos[chave] = true
			x.Problemas = append(x.Problemas, conhecimento.ProblemaFragmento{Fonte: f.Fonte, Parte: f.Parte, Tarefa: tarefa,
				Tipo: conhecimento.ProblemaTituloDiferente, TituloEsperado: t.Titulo, TituloNoTrecho: f.Titulo})
		}
	}
	return x, nil
}

// relatorioDeValidacao é a validação do acervo com a conferência dos títulos, a mesma para a rota e para a
// validar_fragmentos do Caco. Os títulos vêm antes: uma consulta só, enquanto a conferência por fonte pode chegar ao
// prazo e voltar parcial.
func relatorioDeValidacao(ctx context.Context, pool *pgxpool.Pool, base *conhecimento.Servico, tenant pgtype.UUID, arquivo string) (conhecimento.Validacao, error) {
	titulos, problemas, err := conferirTitulos(ctx, pool, tenant)
	if err != nil {
		return conhecimento.Validacao{}, err
	}
	v, err := base.ValidarFragmentos(ctx, tenant, arquivo)
	if err != nil {
		return v, err
	}
	v.Titulos = titulos
	for _, p := range problemas {
		v.AnotarProblema(p)
	}
	return v, nil
}
