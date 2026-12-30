package tarefa

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Privacidade do que vem do ClickUp (spec 102, cenário 9). O NM só tem privacidade por espaço, então pasta, lista ou
// tarefa privada fica de fora com tudo que está dentro. Motivo vazio = pode entrar; na dúvida, não entra.

// citadaFora é a tarefa citada que o token não alcança, ou de espaço que ele não vê: não se liga, mas não é bloqueio.
const citadaFora = "fora"

// lugarClickUp é onde a lista está no ClickUp; Pasta vazia = solta no espaço. Nova (na prévia) = ainda não está no NM, ou o
// lugar foi arquivado ou desarquivado: a gravação vai lê-la inteira. Arquivado = a lista, a pasta ou o espaço está arquivado.
type lugarClickUp struct {
	Lista     string `json:"lista"`
	Pasta     string `json:"pasta,omitempty"`
	Espaco    string `json:"espaco,omitempty"`
	Nova      bool   `json:"nova,omitempty"`
	Arquivado bool   `json:"arquivado,omitempty"`
}

// lugarDaTarefa é a tarefa de cima e o lugar de uma tarefa; achou = false quando o ClickUp recusa a tarefa.
type lugarDaTarefa struct {
	pai    string
	onde   lugarClickUp
	achou  bool
	pagina bool
}

// conferenciaClickUp guarda o que o ClickUp já respondeu nesta execução do job (5 min no máximo): a seguinte pergunta de novo.
type conferenciaClickUp struct {
	motivos map[string]string
	tarefas map[string]lugarDaTarefa
	pastas  map[string][]clickup.Pasta
	// pais é onde estão as listas e pastas que são pai de Doc (lugarDoPai).
	pais     map[string]lugarClickUp
	espacos  []clickup.Espaco
	gestores []db.GestoresAtivosRow
}

// motivoDoItem diz por que a pasta, lista ou tarefa não entra, olhando só ela.
func (e *execucao) motivoDoItem(ctx context.Context, tipo, id string) (string, error) {
	chave := tipo + "/" + id
	if m, ok := e.conferido.motivos[chave]; ok {
		return m, nil
	}
	acesso, err := e.cliente.Privacidade(ctx, e.workspaceID, tipo, id)
	if err != nil {
		return "", fmt.Errorf("conferir privacidade: %w", err)
	}
	motivo := motivoNaoVerificado
	switch acesso {
	case clickup.AcessoAberto:
		motivo = ""
	case clickup.AcessoPrivado:
		motivo = motivoPrivado
	case clickup.AcessoNaoVerificado:
	}
	if e.conferido.motivos == nil {
		e.conferido.motivos = map[string]string{}
	}
	e.conferido.motivos[chave] = motivo
	return motivo, nil
}

// todosEspacos lê os espaços que o token vê, uma vez por execução.
func (e *execucao) todosEspacos(ctx context.Context) ([]clickup.Espaco, error) {
	if e.conferido.espacos == nil {
		es, err := e.cliente.Espacos(ctx, e.workspaceID)
		if err != nil {
			return nil, fmt.Errorf("ler espaços: %w", err)
		}
		e.conferido.espacos = append([]clickup.Espaco{}, es...)
	}
	return e.conferido.espacos, nil
}

// motivoDoEspaco bloqueia o espaço privado que algum gestor passaria a ver sem ser membro dele no ClickUp.
func (e *execucao) motivoDoEspaco(ctx context.Context, id string) (string, error) {
	es, err := e.todosEspacos(ctx)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(es, func(esp clickup.Espaco) bool { return string(esp.ID) == id })
	if i < 0 {
		return citadaFora, nil
	}
	if !es[i].Privado {
		return "", nil
	}
	fora, err := e.gestoresFora(ctx, es[i].Membros)
	if err != nil || len(fora) == 0 {
		return "", err
	}
	return motivoGestorSemAcesso, nil
}

// gestoresFora são os nomes dos gestores e administradores ativos que não estão entre os membros do ClickUp.
func (e *execucao) gestoresFora(ctx context.Context, membros []clickup.Membro) ([]string, error) {
	if e.conferido.gestores == nil {
		gs, err := db.New(e.banco).GestoresAtivos(ctx, e.tenant)
		if err != nil {
			return nil, fmt.Errorf("gestores do escritório: %w", err)
		}
		e.conferido.gestores = append([]db.GestoresAtivosRow{}, gs...)
	}
	var fora []string
	for _, g := range e.conferido.gestores {
		if !slices.ContainsFunc(membros, func(m clickup.Membro) bool {
			id, ok := e.equipe[emailChave(m.Usuario.Email)]
			return ok && id == g.ID
		}) {
			fora = append(fora, g.Nome)
		}
	}
	return fora, nil
}

// pastasDe lê as pastas do espaço, uma vez por execução.
func (e *execucao) pastasDe(ctx context.Context, espaco string) ([]clickup.Pasta, error) {
	if ps, ok := e.conferido.pastas[espaco]; ok {
		return ps, nil
	}
	ps, err := e.cliente.Pastas(ctx, espaco)
	if err != nil {
		return nil, fmt.Errorf("ler pastas: %w", err)
	}
	if e.conferido.pastas == nil {
		e.conferido.pastas = map[string][]clickup.Pasta{}
	}
	e.conferido.pastas[espaco] = ps
	return ps, nil
}

// motivoDaPasta confere a pasta e as de cima dela (subpasta de pasta privada também não entra).
func (e *execucao) motivoDaPasta(ctx context.Context, espaco, pasta string) (string, error) {
	ps, err := e.pastasDe(ctx, espaco)
	if _, recusa := errors.AsType[*clickup.ErrResposta](err); recusa {
		return motivoNaoVerificado, nil
	}
	if err != nil {
		return "", err
	}
	pais := make(map[string]string, len(ps))
	for _, p := range ps {
		pais[string(p.ID)] = string(p.PastaPai)
	}
	for n := 0; pasta != ""; n++ {
		if n > len(ps) {
			return motivoNaoVerificado, nil
		}
		if m, err := e.motivoDoItem(ctx, clickup.TipoPasta, pasta); err != nil || m != "" {
			return m, err
		}
		pasta = pais[pasta]
	}
	return "", nil
}

// motivoDoLugar confere o espaço, a pasta e a lista; o que não se sabe do lugar (vazio) já foi conferido por quem chama.
func (e *execucao) motivoDoLugar(ctx context.Context, l lugarClickUp) (string, error) {
	if l.Espaco != "" {
		if m, err := e.motivoDoEspaco(ctx, l.Espaco); err != nil || m != "" {
			return m, err
		}
	}
	if l.Pasta != "" {
		if m, err := e.motivoDaPasta(ctx, l.Espaco, l.Pasta); err != nil || m != "" {
			return m, err
		}
	}
	if l.Lista == "" {
		return "", nil
	}
	return e.motivoDoItem(ctx, clickup.TipoLista, l.Lista)
}

// maxNiveisDeTarefa é quantas tarefas de cima se conferem; mais que isso conta como não verificado.
const maxNiveisDeTarefa = 50

// motivoDaTarefa confere a tarefa e todas as de cima, venham ou não na mesma página; raiz é a que bloqueia.
func (e *execucao) motivoDaTarefa(ctx context.Context, id string) (raiz, motivo string, err error) {
	for range maxNiveisDeTarefa {
		m, err := e.motivoDoItem(ctx, clickup.TipoTarefa, id)
		if err != nil || m != "" {
			return id, m, err
		}
		l, err := e.lugarDa(ctx, id)
		if err != nil {
			return id, "", err
		}
		if !l.achou {
			return id, motivoNaoVerificado, nil
		}
		if l.pai == "" {
			return "", "", nil
		}
		id = l.pai
	}
	return id, motivoNaoVerificado, nil
}

// lugarDa é o lugar da tarefa: o da página já lida ou, se ela não veio, o que o ClickUp diz dela.
func (e *execucao) lugarDa(ctx context.Context, id string) (lugarDaTarefa, error) {
	if l, ok := e.conferido.tarefas[id]; ok {
		return l, nil
	}
	t, err := e.cliente.Tarefa(ctx, id)
	_, recusa := errors.AsType[*clickup.ErrResposta](err)
	if err != nil && !recusa {
		return lugarDaTarefa{}, fmt.Errorf("ler tarefa: %w", err)
	}
	l := lugarDaTarefa{pai: t.Pai, achou: !recusa, onde: lugarClickUp{Lista: string(t.Lista.ID), Espaco: string(t.Espaco.ID)}}
	if !t.Pasta.Oculta {
		l.onde.Pasta = string(t.Pasta.ID)
	}
	e.anotarTarefa(id, l)
	return l, nil
}

func (e *execucao) anotarTarefa(id string, l lugarDaTarefa) {
	if e.conferido.tarefas == nil {
		e.conferido.tarefas = map[string]lugarDaTarefa{}
	}
	e.conferido.tarefas[id] = l
}

// motivoDaCitada confere a tarefa que outra cita (vínculo, tempo, meta), que pode ser de outra lista ou espaço e só estar
// no mapa de uma rodada antiga: o lugar inteiro, ela e as de cima.
func (e *execucao) motivoDaCitada(ctx context.Context, id string) (string, error) {
	l, err := e.lugarDa(ctx, id)
	if err != nil {
		return "", err
	}
	if !l.achou || (!l.pagina && (l.onde.Espaco == "" || l.onde.Lista == "")) {
		return citadaFora, nil
	}
	if m, err := e.motivoDoLugar(ctx, l.onde); err != nil || m != "" {
		return m, err
	}
	_, m, err := e.motivoDaTarefa(ctx, id)
	return m, err
}
