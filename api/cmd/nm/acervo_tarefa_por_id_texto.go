package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
)

// Texto da tarefa no acervo (spec 091, 3ª rodada): os trechos ativos com o tarefa_id dela (filtro exato, índice
// (tenant_id, tarefa_id) da 0221), juntos por fonte e sem a sobreposição, como o ler_documento.

const (
	origemDoAcervo   = "acervo: trechos ativos com este tarefa_id, juntos em ordem e sem a sobreposição; o mesmo texto em várias fontes aparece uma vez"
	origemDoRegistro = "lido do texto do acervo pelo controladoria.LerClickUp; status, prioridade e prazo como estão no texto"
)

// textoNoAcervo é o texto de uma tarefa no acervo, com as fontes que o têm; registro só quando o NM não tem a tarefa.
type textoNoAcervo struct {
	Origem           string           `json:"origem"`
	Titulo           string           `json:"titulo,omitempty"`
	Fontes           []fonteDoTexto   `json:"fontes"`
	Texto            string           `json:"texto"`
	CaracteresDeFora int              `json:"caracteresDeFora,omitempty"`
	Registro         *registroDoTexto `json:"registro,omitempty"`
	chave            string
}

// fonteDoTexto é o arquivo de onde o texto veio: a fonte, o caminho e o link no Drive (spec 089) e a lista do cabeçalho.
type fonteDoTexto struct {
	FonteID string `json:"fonteId"`
	Nome    string `json:"nome"`
	Caminho string `json:"caminho,omitempty"`
	Link    string `json:"link,omitempty"`
	Lista   string `json:"lista,omitempty"`
	Trechos int    `json:"trechos"`
}

// registroDoTexto é a tarefa lida do texto pelo LerClickUp (spec 077), sem valor que o texto não traz.
type registroDoTexto struct {
	Origem                    string   `json:"origem"`
	Titulo                    string   `json:"titulo,omitempty"`
	Status                    string   `json:"status,omitempty"`
	Prioridade                string   `json:"prioridade,omitempty"`
	Prazo                     string   `json:"prazo,omitempty"`
	Descricao                 string   `json:"descricao,omitempty"`
	DescricaoCaracteresDeFora int      `json:"descricaoCaracteresDeFora,omitempty"`
	Comentarios               []string `json:"comentarios"`
	ComentariosDeFora         int      `json:"comentariosDeFora,omitempty"`
}

// trechoDaFonte é um trecho com a fonte dele e o arquivo do Drive da fonte, quando há.
type trechoDaFonte struct {
	FonteID, Nome, Arquivo, Caminho, Conteudo string
}

// sqlTrechosDaTarefa: trechos da versão ativa de fonte não arquivada, pela fonte e posição; o arquivo do Drive mais
// recente da fonte (drive_arquivos não é único por fonte). Só as fontes que quem pede vê, pelo filtro do BuscarTrechos
// (spec 092, regra 1: marcas conhecimento.ComDirecao/ComAreas no ctx).
const sqlTrechosDaTarefa = `SELECT f.id::text, f.nome, coalesce(d.arquivo_id, ''), coalesce(d.caminho, ''), t.conteudo
	FROM trechos_conhecimento t
	JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
	LEFT JOIN LATERAL (SELECT a.arquivo_id, a.caminho FROM drive_arquivos a
		WHERE a.tenant_id = f.tenant_id AND a.fonte_id = f.id ORDER BY a.modificado_em DESC LIMIT 1) d ON true
	WHERE t.tenant_id = $1 AND t.tarefa_id = $2 AND f.estado <> 'arquivada'
		AND ($3::boolean OR NOT f.restrita_direcao) AND ($3::boolean OR cardinality(f.areas) = 0 OR f.areas && $4::text[])
	ORDER BY f.nome, f.id, t.posicao`

// tarefaEscondida distingue a tarefa que só está em fonte que quem pede não vê (acervo.ErrTarefaSemAcesso) da que
// não existe (spec 092, regra 1).
func tarefaEscondida(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, id string) error {
	var existe bool
	err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM trechos_conhecimento t
		JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
		WHERE t.tenant_id = $1 AND t.tarefa_id = $2 AND f.estado <> 'arquivada')`, tenant, id).Scan(&existe)
	switch {
	case err != nil:
		return fmt.Errorf("tarefa escondida: %w", err)
	case existe:
		return acervo.ErrTarefaSemAcesso
	}
	return acervo.ErrTarefaNaoEncontrada
}

// textosNoAcervo junta os trechos de cada fonte, funde as fontes com o mesmo texto e aplica a cota a cada texto;
// comRegistro lê o registro do texto pelo LerClickUp antes da cota.
func textosNoAcervo(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, id string, comRegistro bool) ([]textoNoAcervo, error) {
	rows, err := pool.Query(ctx, sqlTrechosDaTarefa, tenant, id, conhecimento.DaDirecao(ctx), conhecimento.AreasDe(ctx))
	if err != nil {
		return nil, fmt.Errorf("trechos da tarefa: %w", err)
	}
	ts, err := pgx.CollectRows(rows, pgx.RowToStructByPos[trechoDaFonte])
	if err != nil {
		return nil, fmt.Errorf("trechos da tarefa: %w", err)
	}
	var textos []textoNoAcervo
	for ini := 0; ini < len(ts); {
		fim := ini + 1
		for fim < len(ts) && ts[fim].FonteID == ts[ini].FonteID {
			fim++
		}
		textos = juntarTexto(textos, id, ts[ini:fim])
		ini = fim
	}
	for i := range textos {
		if comRegistro {
			textos[i].Registro = registroDoAcervo(id, textos[i].Texto)
		}
		cota := cotaDeTexto{resta: cotaPorParte}
		textos[i].Texto, textos[i].CaracteresDeFora = cota.caber(textos[i].Texto)
	}
	return textos, nil
}

// juntarTexto junta os trechos de uma fonte e funde com o texto igual de outra fonte. A chave é a da busca
// (chaveDeConteudo): o tarefa_id e o corpo sem o cabeçalho, sem espaços e em minúsculas.
func juntarTexto(textos []textoNoAcervo, id string, ts []trechoDaFonte) []textoNoAcervo {
	titulo, lista, corpos := semCabecalhos(id, ts)
	texto := conhecimento.MascararCredenciais(colarCorpos(corpos))
	f := fonteDoTexto{FonteID: ts[0].FonteID, Nome: ts[0].Nome, Caminho: ts[0].Caminho, Lista: lista, Trechos: len(ts)}
	if ts[0].Arquivo != "" {
		f.Link = "https://drive.google.com/file/d/" + ts[0].Arquivo + "/view"
	}
	chave := id + ":" + strings.ToLower(strings.Join(strings.Fields(texto), ""))
	for i := range textos {
		if textos[i].chave == chave {
			textos[i].Fontes = append(textos[i].Fontes, f)
			return textos
		}
	}
	t := textoNoAcervo{Origem: origemDoAcervo, Titulo: tituloReal(id, conhecimento.MascararCredenciais(titulo)),
		Fontes: []fonteDoTexto{f}, Texto: texto, chave: chave}
	return append(textos, t)
}

// semCabecalhos tira de cada trecho o cabeçalho que a indexação repete em toda parte: "[Tarefa <id>] <título>" e, no
// corte pelo marcador, "Lista: <nome>", que só é cabeçalho se igual em todas as partes (senão é corpo que começa assim).
func semCabecalhos(id string, ts []trechoDaFonte) (titulo, lista string, corpos []string) {
	prefixo := "[Tarefa " + id + "]"
	for _, t := range ts {
		primeira, corpo, _ := strings.Cut(t.Conteudo, "\n")
		if !strings.HasPrefix(primeira, prefixo) {
			corpo = t.Conteudo
		} else if titulo == "" {
			titulo = strings.TrimSpace(strings.TrimPrefix(primeira, prefixo))
		}
		corpos = append(corpos, corpo)
	}
	segunda, _, _ := strings.Cut(corpos[0], "\n")
	cabecalho := strings.HasPrefix(segunda, "Lista: ")
	for _, c := range corpos {
		cabecalho = cabecalho && (c == segunda || strings.HasPrefix(c, segunda+"\n"))
	}
	if !cabecalho {
		return titulo, "", corpos
	}
	for i, c := range corpos {
		corpos[i] = strings.TrimPrefix(strings.TrimPrefix(c, segunda), "\n")
	}
	return titulo, strings.TrimPrefix(segunda, "Lista: "), corpos
}

// colarCorpos junta os corpos em ordem sem a sobreposição: a regra de drive.colar (drive/ler_documento.go:218), que
// não é exportada.
func colarCorpos(corpos []string) string {
	var b strings.Builder
	for i, c := range corpos {
		if i > 0 {
			c = semSobreposicaoDe(corpos[i-1], c)
		}
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(c)
	}
	return b.String()
}

// semSobreposicaoDe tira do começo de t a cauda do corpo anterior que a indexação repete (cópia de
// drive.semSobreposicao, drive/ler_documento.go:208).
func semSobreposicaoDe(anterior, t string) string {
	for n := min(len(t), len(anterior), 1024); n > 0; n-- {
		if strings.HasSuffix(anterior, t[:n]) {
			return strings.TrimPrefix(t[n:], "\n")
		}
	}
	return t
}

// tituloReal tira o título que o LerClickUp e o corte põem quando o texto não tem um (controladoria/clickup_ler.go:63).
func tituloReal(id, titulo string) string {
	if titulo == "Tarefa do ClickUp "+id {
		return ""
	}
	return titulo
}

// campoDoExport é a linha "**Status:** valor" (e Prioridade, Prazo) do export (controladoria/clickup_ler_test.go:5). O
// valor vai como está: o LerClickUp traduz o status para os três da 045 e põe pendente e média quando o campo falta
// (controladoria/clickup_ler.go:42,73,87), o que aqui seria inventar.
var campoDoExport = regexp.MustCompile(`(?m)^[ \t]*\*\*(Status|Prioridade|Prazo):\*\*[ \t]*(.*?)[ \t]*$`)

// registroDoAcervo lê o registro do texto pelo LerClickUp. O corte pelo marcador tira o marcador do trecho, então ele
// volta sintético no começo; vale o último registro com o ID (trecho antigo ainda pode trazer o marcador original).
func registroDoAcervo(id, texto string) *registroDoTexto {
	regs := controladoria.LerClickUp("<!-- registro-clickup:" + id + " -->\n" + texto)
	var achado controladoria.RegistroClickUp
	for _, r := range regs {
		if r.ID == id {
			achado = r
		}
	}
	campos := map[string]string{}
	for _, m := range campoDoExport.FindAllStringSubmatch(texto, -1) {
		if _, ja := campos[m[1]]; !ja {
			campos[m[1]] = m[2]
		}
	}
	r := &registroDoTexto{Origem: origemDoRegistro, Titulo: tituloReal(id, achado.Titulo), Status: campos["Status"],
		Prioridade: campos["Prioridade"], Prazo: campos["Prazo"], Comentarios: []string{}}
	cota := cotaDeTexto{resta: cotaPorParte}
	r.Descricao, r.DescricaoCaracteresDeFora = cota.caber(achado.Descricao)
	for _, c := range achado.Comentarios {
		if len(r.Comentarios) == maxItensDaTarefa || !cota.cabe(c) {
			break
		}
		r.Comentarios = append(r.Comentarios, c)
	}
	r.ComentariosDeFora = len(achado.Comentarios) - len(r.Comentarios)
	return r
}
