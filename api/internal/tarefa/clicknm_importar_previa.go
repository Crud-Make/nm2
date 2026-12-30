package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Prévia (spec 102, cenário 11): lê o ClickUp como a gravação leria e só conta. No NM grava o andamento, os bloqueios e
// os conflitos; espaço, lista, tarefa, comentário e anexo, nunca.

const (
	tipoSubtarefa        = "subtarefa"
	maxGestoresSemAcesso = 100
	tipoPreviaComentario = "comentario"
	tipoPreviaAnexo      = "anexo"
)

// tiposDaPrevia são os tipos do ItemDaPrevia do contrato, na ordem em que saem.
var tiposDaPrevia = []string{tipoMapaEspaco, tipoMapaPasta, tipoMapaLista, tipoMapaTarefa, tipoSubtarefa, tipoPreviaComentario, tipoPreviaAnexo}

// itemDaPrevia é o ItemDaPrevia do contrato.
type itemDaPrevia struct {
	Tipo       string `json:"tipo"`
	Novos      int    `json:"novos"`
	AAtualizar int    `json:"aAtualizar"`
	SemMudanca int    `json:"semMudanca"`
	Bloqueados int    `json:"bloqueados"`
	Pendentes  int    `json:"pendentes"`
}

// previaImportacao é o PreviaImportacao do contrato.
type previaImportacao struct {
	Itens             []*itemDaPrevia `json:"itens"`
	GestoresSemAcesso []string        `json:"gestoresSemAcesso"`
	FeitaEm           time.Time       `json:"feitaEm"`
}

// andamentoPrevia é a prévia pela metade, no cursor: o que já foi contado e a próxima lista de execucao.lugares.
type andamentoPrevia struct {
	Itens      []*itemDaPrevia `json:"itens"`
	Gestores   []string        `json:"gestores"`
	Listas     bool            `json:"listas"`
	ProximaVez int             `json:"proximaVez"`
}

func (p *andamentoPrevia) item(tipo string) *itemDaPrevia {
	i := slices.IndexFunc(p.Itens, func(it *itemDaPrevia) bool { return it.Tipo == tipo })
	return p.Itens[i]
}

// fora conta n itens que não entram: pendente é o que alguém ainda pode decidir. Fora da prévia (nil) não conta nada.
func (p *andamentoPrevia) fora(tipo, motivo string, n int) {
	if p == nil {
		return
	}
	if motivo == motivoNaoVerificado || motivo == motivoFicouPrivado {
		p.item(tipo).Pendentes += n
		return
	}
	p.item(tipo).Bloqueados += n
}

// comecarPrevia joga fora o andamento de outra rodada; as listas a ler inteiras ficam.
func (e *execucao) comecarPrevia() {
	e.previa = &andamentoPrevia{Gestores: []string{}}
	for _, t := range tiposDaPrevia {
		e.previa.Itens = append(e.previa.Itens, &itemDaPrevia{Tipo: t})
	}
	e.cursor, e.progresso, e.relatorio = cursorImportacao{Fase: fasePrevia}, progressoImportacao{}, novoRelatorio()
	e.lugares, e.nomes, e.aReler, e.limparBloqueios = []lugarClickUp{}, nil, nil, true
}

// importarPrevia é o rodar da fase: um espaço por passo e depois uma página de lista por passo.
func importarPrevia(ctx context.Context, e *execucao) (bool, error) {
	if !e.previa.Listas {
		return false, e.previaDoEspaco(ctx)
	}
	if e.previa.ProximaVez >= len(e.lugares) {
		return true, nil
	}
	return false, e.previaDaPagina(ctx, e.lugares[e.previa.ProximaVez])
}

// previaDoEspaco conta o espaço, as pastas e as listas; o cursor guarda em Pagina o próximo espaço.
func (e *execucao) previaDoEspaco(ctx context.Context) error {
	espacos, err := e.todosEspacos(ctx)
	if err != nil {
		return err
	}
	i := e.cursor.Pagina
	espacos = e.escolhidos(espacos)
	if i >= len(espacos) {
		e.previa.Listas = true
		e.somarTotal(tipoMapaLista, len(e.lugares))
		return e.gravar(ctx, cursorImportacao{Fase: fasePrevia}, nil)
	}
	if i == 0 {
		e.somarTotal(tipoMapaEspaco, len(espacos))
	}
	antes := len(e.lugares)
	lido, err := e.lerEspaco(ctx, espacos[i])
	if err != nil {
		return err
	}
	if !lido.bloqueado {
		if err := e.contarEstrutura(ctx, lido, e.lugares[antes:]); err != nil {
			return err
		}
	}
	e.contagem(tipoMapaEspaco).Feitos++
	return e.gravar(ctx, cursorImportacao{Fase: fasePrevia, Pagina: i + 1}, nil)
}

// contarEstrutura separa o novo do que já está no NM e anota os gestores que passariam a ver o espaço.
func (e *execucao) contarEstrutura(ctx context.Context, l espacoLido, lugares []lugarClickUp) error {
	espaco, pastas, listas := map[string]nomeLido{string(l.espaco.ID): {l.espaco.Nome, l.espaco.Arquivado}}, map[string]nomeLido{}, map[string]nomeLido{}
	for _, p := range l.pastas {
		pastas[string(p.pasta.ID)] = nomeLido{p.pasta.Nome, p.pasta.Arquivada}
	}
	for _, ls := range l.listas() {
		listas[string(ls.ID)] = nomeLido{ls.Nome, ls.Arquivada}
	}
	mudouEspaco, err := e.contarNomes(ctx, tipoMapaEspaco, "", espaco)
	if err != nil {
		return err
	}
	mudouPasta, err := e.contarNomes(ctx, tipoMapaPasta, string(l.espaco.ID), pastas)
	if err != nil {
		return err
	}
	mudouLista, err := e.contarNomes(ctx, tipoMapaLista, string(l.espaco.ID), listas)
	if err != nil {
		return err
	}
	for i, l := range lugares {
		lugares[i].Nova = mudouEspaco[l.Espaco] || mudouPasta[l.Pasta] || mudouLista[l.Lista]
	}
	fora, err := e.gestoresFora(ctx, l.espaco.Membros)
	for _, nome := range fora {
		if !slices.Contains(e.previa.Gestores, nome) && len(e.previa.Gestores) < maxGestoresSemAcesso {
			e.previa.Gestores = append(e.previa.Gestores, nome)
		}
	}
	return err
}

// nomeLido é o que se compara com o NM no espaço, na pasta e na lista.
type nomeLido struct {
	nome      string
	arquivado bool
}

// contarNomes conta pelo nome: sem par no espaço do NM é novo; com outro nome, ou arquivado só de um lado, é a atualizar. Devolve
// os novos e os arquivados só de um lado, como o mudou_arquivo da gravação.
func (e *execucao) contarNomes(ctx context.Context, tipo, espaco string, nomes map[string]nomeLido) (map[string]bool, error) {
	ids := make([]string, 0, len(nomes))
	for id := range nomes {
		ids = append(ids, id)
	}
	linhas, err := db.New(e.banco).NomesImportados(ctx, db.NomesImportadosParams{TenantID: e.tenant, Fonte: FonteClickUp, Tipo: tipo,
		IdsExternos: ids, EspacoExterno: espaco})
	if err != nil {
		return nil, fmt.Errorf("nomes de %s: %w", tipo, err)
	}
	noNM := make(map[string]nomeLido, len(linhas))
	for _, l := range linhas {
		noNM[l.IDExterno] = nomeLido{l.Nome, l.Arquivado}
	}
	it, mudou := e.previa.item(tipo), map[string]bool{}
	for id, lido := range nomes {
		atual, ja := noNM[id]
		mudou[id] = !ja || atual.arquivado != lido.arquivado
		switch {
		case !ja:
			it.Novos++
		case atual != lido:
			it.AAtualizar++
		default:
			it.SemMudanca++
		}
	}
	return mudou, nil
}

// concluirPrevia para em aguardando com a contagem; nada foi importado, então não publica evento.
func (i *ImportadorClickUp) concluirPrevia(ctx context.Context, e *execucao) error {
	previa, err := json.Marshal(previaImportacao{Itens: e.previa.Itens, GestoresSemAcesso: e.previa.Gestores, FeitaEm: time.Now().UTC()})
	if err != nil {
		return fmt.Errorf("prévia da importação: %w", err)
	}
	if _, err := db.New(i.banco).ConcluirPrevia(ctx, db.ConcluirPreviaParams{Previa: previa, TenantID: e.tenant, ID: e.id}); err != nil {
		return fmt.Errorf("gravar prévia: %w", err)
	}
	return nil
}
