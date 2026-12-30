package clickup

import (
	"context"
	"encoding/json"
	"errors"
	"path"
	"strings"
	"time"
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

// MascararValor limpa o valor de um campo; quando o nome do campo já é o rótulo ("Senha do portal"), sai o valor inteiro.
func (m *Mascarado) MascararValor(campo, valor string) (limpo string, tinha bool) {
	if sonda := campo + ": x"; strings.TrimSpace(valor) != "" && m.mascara(sonda) != sonda {
		return m.marcador, valor != m.marcador
	}
	return m.Mascarar(valor)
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

func (m *Mascarado) limparTarefa(t *Tarefa) {
	textos := []*string{&t.Nome, &t.Descricao, &t.DescricaoMarkdown}
	for i := range t.Checklists {
		textos = append(textos, &t.Checklists[i].Nome)
		for j := range t.Checklists[i].Itens {
			textos = append(textos, &t.Checklists[i].Itens[j].Nome)
		}
	}
	t.TinhaCredencial = m.limpar(textos...)
	for i := range t.Campos {
		t.TinhaCredencial = m.limparCampo(&t.Campos[i]) || t.TinhaCredencial
	}
	for i := range t.Anexos {
		t.TinhaCredencial = m.limparAnexo(&t.Anexos[i]) || t.TinhaCredencial
	}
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

// limparComentario confere também os trechos juntos: a senha pode estar partida entre dois deles.
func (m *Mascarado) limparComentario(c *Comentario) {
	var trechos strings.Builder
	for _, t := range c.Trechos {
		trechos.WriteString(t.Texto)
	}
	inteiro := trechos.String()
	noTexto, nosTrechos := m.limpar(&c.Texto), m.limpar(&inteiro)
	if nosTrechos {
		c.Trechos = []TrechoComentario{{Texto: inteiro}}
	}
	c.TinhaCredencial = noTexto || nosTrechos
}

func (m *Mascarado) limparMeta(g *Meta) {
	textos := []*string{&g.Nome, &g.Descricao}
	for i := range g.Alvos {
		textos = append(textos, &g.Alvos[i].Nome, &g.Alvos[i].Unidade)
	}
	g.TinhaCredencial = m.limpar(textos...)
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
	return cada(ps, func(p *PaginaDoc) { p.TinhaCredencial = m.limpar(&p.Nome, &p.Conteudo) }), err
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
		l.TinhaCredencial = m.limpar(&l.Descricao)
		m.limpar(&l.Tarefa.Nome)
	}), err
}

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
