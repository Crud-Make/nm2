package clickup

import (
	"context"
	"encoding/json"
	"errors"
	"path"
	"strings"
	"time"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
)

// ErrSemMascara recusa a leitura sem uma função que tire as credenciais: nenhum texto entra no NM em claro.
var ErrSemMascara = errors.New("clickup: leitura sem a máscara de credenciais")

// Mascara devolve o texto sem o valor das senhas e chaves anotadas nele.
type Mascara func(texto string) string

// semTexto é o que Mascarado entrega como veio: pessoas, privacidade, configuração, passagem por status e os bytes do
// anexo. Método novo do Cliente só chega ao importador se entrar aqui ou ganhar a versão mascarada.
type semTexto interface {
	Workspaces(ctx context.Context) ([]Workspace, error)
	Campos(ctx context.Context, listaID string) ([]Campo, error)
	Tags(ctx context.Context, espacoID string) ([]Tag, error)
	TiposDeTarefa(ctx context.Context, workspaceID string) ([]TipoDeTarefa, error)
	Lugar(ctx context.Context, tipo, id string) (Lugar, error)
	Privacidade(ctx context.Context, workspaceID, tipo, id string) (Acesso, error)
	Passagens(ctx context.Context, ids []string) (map[string][]Passagem, error)
	BaixarAnexo(ctx context.Context, endereco string) ([]byte, string, error)
}

// Mascarado é o Cliente com os textos livres já sem credencial (spec 102, cenário 13); o item que trazia uma vem com
// TinhaCredencial. Id, URL, e-mail, data, tag, status e opção não mudam.
type Mascarado struct {
	semTexto
	cru      *Cliente
	mascara  Mascara
	marcador string
}

// NovoMascarado devolve o leitor com os textos passados por m; sem m, ou com uma que não tira nada, ErrSemMascara.
func NovoMascarado(c *Cliente, m Mascara) (*Mascarado, error) {
	const rotulo, valor = "senha: ", "x"
	if m == nil || m(rotulo+valor) == rotulo+valor {
		return nil, ErrSemMascara
	}
	return &Mascarado{semTexto: c, cru: c, mascara: m, marcador: strings.TrimPrefix(m(rotulo+valor), rotulo)}, nil
}

// Mascarar limpa o texto e diz se havia credencial.
func (m *Mascarado) Mascarar(texto string) (limpo string, tinha bool) {
	limpo = m.mascara(texto)
	return limpo, limpo != texto
}

// MascararValor limpa o valor de um campo; quando o nome do campo já é o rótulo ("Senha do portal"), sai o valor inteiro,
// menos quando ele só diz que a senha falta ("Pendente"); com número ou símbolo de senha no meio, na dúvida, sai.
func (m *Mascarado) MascararValor(campo, valor string) (limpo string, tinha bool) {
	if segredo.NomeDeCredencial(campo) && (!segredo.DizQueFalta(valor) || strings.ContainsAny(valor, "0123456789@#$*")) {
		return m.marcador, valor != m.marcador
	}
	return m.mascararCom(strings.TrimRight(campo, ": "), ": ", valor)
}

// MascararCorpo limpa o texto com o título dele por contexto: embaixo de "Senha do INSS" a palavra sozinha é a senha.
func (m *Mascarado) MascararCorpo(titulo, corpo string) (limpo string, tinha bool) {
	// com ":" no lugar do hífen, "Ligar para o cliente" embaixo de "Recuperar senha" perderia o "Ligar"
	return m.mascararCom(strings.TrimRight(titulo, ": "), " - ", corpo)
}

// mascararCom limpa o texto com o que diz de que ele é na frente ("Acesso gov.br: login / senha") e devolve só o texto.
func (m *Mascarado) mascararCom(contexto, separador, texto string) (limpo string, tinha bool) {
	junto := m.mascara(contexto + separador + texto)
	// a máscara troca por ": " o que separa o rótulo da senha; se mudou o próprio contexto, o texto é limpo sozinho
	for _, prefixo := range []string{contexto + separador, strings.TrimRight(contexto, ": ") + ": "} {
		if limpo, ok := strings.CutPrefix(junto, prefixo); ok {
			return limpo, limpo != texto
		}
	}
	return m.Mascarar(texto)
}

// limpar mascara cada texto no lugar e diz se algum trazia credencial.
func (m *Mascarado) limpar(textos ...*string) bool {
	alguma := false
	for _, t := range textos {
		limpo, tinha := m.Mascarar(*t)
		*t, alguma = limpo, alguma || tinha
	}
	return alguma
}

// limparComTitulo limpa no lugar o título e os textos que ele encabeça.
func (m *Mascarado) limparComTitulo(titulo *string, corpos ...*string) bool {
	tinha := m.limpar(titulo)
	for _, c := range corpos {
		limpo, mudou := m.MascararCorpo(*titulo, *c)
		*c, tinha = limpo, tinha || mudou
	}
	return tinha
}

func (m *Mascarado) limparTarefa(t *Tarefa) {
	t.TinhaCredencial = m.limparComTitulo(&t.Nome, &t.Descricao, &t.DescricaoMarkdown)
	cada(t.Equipes, m.limparEquipe)
	for i := range t.Checklists {
		ck := &t.Checklists[i]
		itens := make([]*string, len(ck.Itens))
		for j := range ck.Itens {
			itens[j] = &ck.Itens[j].Nome
			if q := ck.Itens[j].Equipe; q != nil {
				m.limparEquipe(q)
			}
		}
		t.TinhaCredencial = m.LimparChecklist(&ck.Nome, itens...) || t.TinhaCredencial
	}
	for i := range t.Campos {
		t.TinhaCredencial = m.limparCampo(&t.Campos[i]) || t.TinhaCredencial
	}
	for i := range t.Anexos {
		t.TinhaCredencial = m.limparAnexo(&t.Anexos[i]) || t.TinhaCredencial
	}
}

// LimparChecklist limpa no lugar o nome e os itens, cada um com o nome da checklist e o item de cima por contexto.
func (m *Mascarado) LimparChecklist(nome *string, itens ...*string) bool {
	tinha, acima := m.limparComTitulo(nome, itens...), ""
	for _, item := range itens {
		limpo, mudou := m.mascararCom(acima, "\n", *item)
		*item, acima, tinha = limpo, limpo, tinha || mudou
	}
	return tinha
}

// camposDeTexto são os tipos de campo com texto livre; a fórmula que deu texto entra no NM como texto.
var camposDeTexto = map[string]bool{"short_text": true, "text": true, "formula": true}

func (m *Mascarado) limparCampo(c *Campo) bool {
	var valor string
	if !camposDeTexto[c.Tipo] || json.Unmarshal(c.Valor, &valor) != nil {
		return false
	}
	limpo, tinha := m.MascararValor(c.Nome, valor)
	if tinha {
		c.Valor, _ = json.Marshal(limpo) // texto sempre vira JSON
	}
	return tinha
}

// limparAnexo limpa o título sem perder a extensão, que diz ao NM o tipo do arquivo.
func (m *Mascarado) limparAnexo(a *Anexo) bool {
	ext := path.Ext(a.Titulo)
	if !strings.EqualFold(ext, "."+a.Extensao) {
		ext = ""
	}
	nome := strings.TrimSuffix(a.Titulo, ext)
	tinha := m.limpar(&nome)
	a.Titulo = nome + ext
	return tinha
}

// limparCorpo limpa o comentário dentro do bloco do export do ClickUp: só nele a máscara trata a palavra sozinha como senha.
func (m *Mascarado) limparCorpo(texto *string) bool {
	limpo, tinha := m.mascararCom("```text", "\n", *texto)
	*texto = limpo
	return tinha
}

// limparComentario confere também os trechos juntos: a senha pode estar partida entre dois deles.
func (m *Mascarado) limparComentario(c *Comentario) {
	var trechos strings.Builder
	for _, t := range c.Trechos {
		trechos.WriteString(t.Texto)
	}
	inteiro := trechos.String()
	noTexto, nosTrechos := m.limparCorpo(&c.Texto), m.limparCorpo(&inteiro)
	if nosTrechos {
		c.Trechos = []TrechoComentario{{Texto: inteiro}}
	}
	c.TinhaCredencial = noTexto || nosTrechos
}

func (m *Mascarado) limparMeta(g *Meta) {
	g.TinhaCredencial = m.limparComTitulo(&g.Nome, &g.Descricao)
	for i := range g.Alvos {
		g.TinhaCredencial = m.limpar(&g.Alvos[i].Nome, &g.Alvos[i].Unidade) || g.TinhaCredencial
	}
}

// cada aplica limpar a todos os itens lidos.
func cada[T any](itens []T, limpar func(*T)) []T {
	for i := range itens {
		limpar(&itens[i])
	}
	return itens
}

// Tarefas é Cliente.Tarefas sem credencial.
func (m *Mascarado) Tarefas(ctx context.Context, listaID string, pagina int, mudadasDesde time.Time) ([]Tarefa, bool, error) {
	ts, ultima, err := m.cru.Tarefas(ctx, listaID, pagina, mudadasDesde)
	return cada(ts, m.limparTarefa), ultima, err
}

// Tarefa é Cliente.Tarefa sem credencial.
func (m *Mascarado) Tarefa(ctx context.Context, id string) (Tarefa, error) {
	t, err := m.cru.Tarefa(ctx, id)
	m.limparTarefa(&t)
	return t, err
}

// Comentarios é Cliente.Comentarios sem credencial.
func (m *Mascarado) Comentarios(ctx context.Context, tarefaID string) ([]Comentario, error) {
	cs, err := m.cru.Comentarios(ctx, tarefaID)
	return cada(cs, m.limparComentario), err
}

// Respostas é Cliente.Respostas sem credencial.
func (m *Mascarado) Respostas(ctx context.Context, comentarioID string) ([]Comentario, error) {
	rs, err := m.cru.Respostas(ctx, comentarioID)
	return cada(rs, m.limparComentario), err
}

// Docs é Cliente.Docs sem credencial no nome.
func (m *Mascarado) Docs(ctx context.Context, workspaceID, cursor string, arquivados bool) ([]Doc, string, error) {
	ds, proximo, err := m.cru.Docs(ctx, workspaceID, cursor, arquivados)
	return cada(ds, func(d *Doc) { d.TinhaCredencial = m.limpar(&d.Nome) }), proximo, err
}

// PaginasDoDoc é Cliente.PaginasDoDoc sem credencial.
func (m *Mascarado) PaginasDoDoc(ctx context.Context, workspaceID, docID string) ([]PaginaDoc, error) {
	ps, err := m.cru.PaginasDoDoc(ctx, workspaceID, docID)
	return cada(ps, func(p *PaginaDoc) { p.TinhaCredencial = m.limparComTitulo(&p.Nome, &p.Conteudo) }), err
}

// Metas é Cliente.Metas sem credencial.
func (m *Mascarado) Metas(ctx context.Context, workspaceID string) (soltas []Meta, pastas []PastaDeMetas, err error) {
	soltas, pastas, err = m.cru.Metas(ctx, workspaceID)
	return cada(soltas, m.limparMeta), cada(pastas, func(p *PastaDeMetas) {
		p.TinhaCredencial = m.limpar(&p.Nome)
		cada(p.Metas, m.limparMeta)
	}), err
}

// Meta é Cliente.Meta sem credencial.
func (m *Mascarado) Meta(ctx context.Context, metaID string) (Meta, error) {
	g, err := m.cru.Meta(ctx, metaID)
	m.limparMeta(&g)
	return g, err
}

// TimeEntries é Cliente.TimeEntries sem credencial.
func (m *Mascarado) TimeEntries(ctx context.Context, workspaceID string, assignees []string, de, ate time.Time) ([]LancamentoTempo, error) {
	ls, err := m.cru.TimeEntries(ctx, workspaceID, assignees, de, ate)
	return cada(ls, func(l *LancamentoTempo) {
		m.limpar(&l.Tarefa.Nome)
		l.Descricao, l.TinhaCredencial = m.MascararCorpo(l.Tarefa.Nome, l.Descricao)
	}), err
}

// Equipes é Cliente.Equipes sem credencial no nome.
func (m *Mascarado) Equipes(ctx context.Context, workspaceID string) ([]Equipe, error) {
	es, err := m.cru.Equipes(ctx, workspaceID)
	return cada(es, m.limparEquipe), err
}

func (m *Mascarado) limparEquipe(q *Equipe) { m.limpar(&q.Nome) }

// Espacos é Cliente.Espacos sem credencial no nome.
func (m *Mascarado) Espacos(ctx context.Context, workspaceID string) ([]Espaco, error) {
	es, err := m.cru.Espacos(ctx, workspaceID)
	return cada(es, func(e *Espaco) { m.limpar(&e.Nome) }), err
}

// Pastas é Cliente.Pastas sem credencial no nome.
func (m *Mascarado) Pastas(ctx context.Context, espacoID string) ([]Pasta, error) {
	ps, err := m.cru.Pastas(ctx, espacoID)
	return cada(ps, func(p *Pasta) { m.limpar(&p.Nome) }), err
}

// Listas é Cliente.Listas sem credencial.
func (m *Mascarado) Listas(ctx context.Context, pastaID string) ([]Lista, error) {
	ls, err := m.cru.Listas(ctx, pastaID)
	return cada(ls, m.limparLista), err
}

// ListasSemPasta é Cliente.ListasSemPasta sem credencial.
func (m *Mascarado) ListasSemPasta(ctx context.Context, espacoID string) ([]Lista, error) {
	ls, err := m.cru.ListasSemPasta(ctx, espacoID)
	return cada(ls, m.limparLista), err
}

func (m *Mascarado) limparLista(l *Lista) { m.limpar(&l.Nome, &l.Conteudo) }
