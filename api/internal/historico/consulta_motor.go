package historico

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

// linhaConsulta é um registro já permitido; conteudo é o hash_linha (histórico) ou o atualizada_em (atual).
type linhaConsulta struct {
	item     ItemRegistro
	conteudo string
}

// filtrar devolve os registros que passam, deduplicados por ID e na ordem pedida.
func filtrar(linhas []linhaConsulta, r filtroResolvido, ordenar string) []linhaConsulta {
	vistos := map[string]bool{}
	var saida []linhaConsulta
	for _, l := range linhas {
		if r.aceita(l.item) && !vistos[l.item.IDExterno] {
			vistos[l.item.IDExterno] = true
			saida = append(saida, l)
		}
	}
	slices.SortFunc(saida, func(a, b linhaConsulta) int {
		return cmp.Or(cmp.Compare(chaveOrdem(a.item, ordenar), chaveOrdem(b.item, ordenar)), cmp.Compare(a.item.Linha, b.item.Linha))
	})
	return saida
}

// chaveOrdem é a chave da paginação, igual à da query ListarRegistrosHistoricos: o par (chave, linha) ordena.
func chaveOrdem(i ItemRegistro, ordenar string) string {
	switch ordenar {
	case "id":
		return i.IDExterno
	case "prazo":
		if i.PrazoEm == nil {
			return "~"
		}
		return i.PrazoEm.UTC().Format("2006-01-02T15:04:05")
	}
	return fmt.Sprintf("%010d", i.Linha)
}

// posicao é o último (chave, linha) entregue; zero é o começo.
type posicao struct {
	Chave string `json:"c"`
	Linha int    `json:"l"`
}

func (p posicao) antes(chave string, linha int) bool {
	return cmp.Or(cmp.Compare(p.Chave, chave), cmp.Compare(p.Linha, linha)) < 0
}

// pagina corta depois da posição e devolve a última posição se houver mais.
func pagina(linhas []linhaConsulta, ordenar string, depois posicao, tamanho int) ([]linhaConsulta, *posicao) {
	inicio := len(linhas)
	for k, l := range linhas {
		if depois.antes(chaveOrdem(l.item, ordenar), l.item.Linha) {
			inicio = k
			break
		}
	}
	fim := min(inicio+tamanho, len(linhas))
	corte := linhas[inicio:fim]
	if fim < len(linhas) && len(corte) > 0 {
		u := corte[len(corte)-1].item
		return corte, &posicao{Chave: chaveOrdem(u, ordenar), Linha: u.Linha}
	}
	return corte, nil
}

// rotulos das lacunas: chave nula com o rótulo que diz qual lacuna é.
const (
	rotuloNulo       = "(nulo)"
	rotuloListaVazia = "(lista vazia)"
	rotuloSemData    = "(sem data válida)"
)

// agrupar conta IDs distintos por grupo; por responsável a tarefa conta em cada um (multiValor).
func agrupar(linhas []linhaConsulta, por string, pessoas identificacao) ([]Grupo, bool, error) {
	conta := map[string]*Grupo{}
	somar := func(chave *string, rotulo string) {
		k := rotulo
		if chave != nil {
			k = "v:" + *chave
		}
		if conta[k] == nil {
			conta[k] = &Grupo{Chave: chave, Rotulo: rotulo}
		}
		conta[k].Total++
	}
	for _, l := range linhas {
		if err := somarGrupo(l.item, por, pessoas, somar); err != nil {
			return nil, false, err
		}
	}
	grupos := make([]Grupo, 0, len(conta))
	for _, g := range conta {
		grupos = append(grupos, *g)
	}
	slices.SortFunc(grupos, compararGrupos)
	return grupos, por == "responsavel", nil
}

func compararGrupos(a, b Grupo) int {
	switch {
	case a.Chave == nil && b.Chave != nil:
		return 1
	case a.Chave != nil && b.Chave == nil:
		return -1
	case a.Chave != nil && b.Chave != nil:
		return cmp.Compare(*a.Chave, *b.Chave)
	}
	return cmp.Compare(a.Rotulo, b.Rotulo)
}

// somarGrupo põe o registro no(s) grupo(s) da dimensão.
func somarGrupo(i ItemRegistro, por string, pessoas identificacao, somar func(*string, string)) error {
	texto := map[string]*string{"espaco": i.Espaco, "pasta": i.Pasta, "lista": i.Lista, "status": i.StatusHistorico,
		"prioridade": i.PrioridadeHistorica, "validacao_operacional": i.ValidacaoOperacional}
	if v, ok := texto[por]; ok {
		if v == nil {
			somar(nil, rotuloNulo)
			return nil
		}
		somar(v, *v)
		return nil
	}
	switch por {
	case "responsavel":
		somarResponsaveis(i, pessoas, somar)
	case "situacao_prazo":
		s := situacaoDoPrazo(i.PrazoTexto, i.PrazoEm)
		somar(&s, s)
	case "mes_prazo":
		if i.PrazoEm == nil {
			somar(nil, map[bool]string{true: rotuloNulo, false: rotuloSemData}[i.PrazoTexto == nil])
			return nil
		}
		mes := i.PrazoEm.In(fusoBrasilia()).Format("2006-01")
		somar(&mes, mes)
	default:
		return fmt.Errorf("%w: agruparPor desconhecido", ErrConsultaInvalida)
	}
	return nil
}

// somarResponsaveis conta a tarefa uma vez em cada pessoa, com o rótulo legível (spec 094, responsáveis).
func somarResponsaveis(i ItemRegistro, pessoas identificacao, somar func(*string, string)) {
	switch situacaoResponsaveis(i) {
	case "nulo":
		somar(nil, rotuloNulo)
	case "lista_vazia":
		somar(nil, rotuloListaVazia)
	default:
		for _, n := range pessoas.rotulosDe(i.Responsaveis) {
			somar(&n, n)
		}
	}
}

// fusoBrasilia cai em UTC-3 fixo se o sistema não tiver a base de fusos (Brasília não tem horário de verão desde 2019).
func fusoBrasilia() *time.Location {
	if f, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return f
	}
	return time.FixedZone("America/Sao_Paulo", -3*60*60)
}

// avisosDe diz quando há validação operacional pendente: o texto, sem acento e sem caixa, contém "pendente".
func avisosDe(linhas []linhaConsulta) []string {
	for _, l := range linhas {
		if v := l.item.ValidacaoOperacional; v != nil && strings.Contains(normalizarFiltro(*v), "pendente") {
			return []string{avisoPendente}
		}
	}
	return []string{}
}
