package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Senhas e chaves do ClickUp (spec 102, cenário 13): quem as tira é a leitura (clickup.Mascarado). Aqui o relatório diz em
// que item havia, sem o valor, e o que o NM guardou antes disso sai limpo no histórico, no conflito e no relatório.

// credencialRetirada é um item de RelatorioImportacao.credenciais.
type credencialRetirada struct {
	Tipo      string `json:"tipo"`
	IDExterno string `json:"idExterno"`
	Nome      string `json:"nome,omitempty"`
	// TarefaIDExterno é a tarefa que a tela abre no ClickUp; o Doc fora de tarefa e a meta não têm.
	TarefaIDExterno string `json:"tarefaIdExterno,omitempty"`
}

func (c credencialRetirada) chave() string { return c.Tipo + ":" + c.IDExterno }

// retirou registra o item uma vez por rodada, mesmo com várias senhas nele ou lido de novo pelo job retomado; passa de
// 500, só conta, e a chave segue no cursor.
func (r *relatorioImportacao) retirou(c credencialRetirada) {
	ja := func(o credencialRetirada) bool { return o.chave() == c.chave() }
	if slices.ContainsFunc(r.Credenciais, ja) || slices.Contains(r.credenciaisAlem, c.chave()) {
		return
	}
	r.CredenciaisTotal++
	if len(r.Credenciais) < maxListaRelatorio {
		r.Credenciais = append(r.Credenciais, c)
		return
	}
	r.credenciaisAlem = append(r.credenciaisAlem, c.chave())
}

// anotarTarefas registra as que traziam credencial e devolve todas; só recebe as já liberadas pela privacidade.
func (r *relatorioImportacao) anotarTarefas(ts ...clickup.Tarefa) []clickup.Tarefa {
	for _, t := range ts {
		if t.TinhaCredencial {
			r.retirou(credencialRetirada{Tipo: tipoMapaTarefa, IDExterno: t.ID, Nome: t.Nome, TarefaIDExterno: t.ID})
		}
	}
	return ts
}

// lerComentarios lê os comentários da tarefa e registra os que traziam credencial.
func (e *execucao) lerComentarios(ctx context.Context, t clickup.Tarefa) ([]clickup.Comentario, error) {
	cs, err := e.cliente.Comentarios(ctx, t.ID)
	if err != nil {
		return nil, fmt.Errorf("comentários da tarefa: %w", err)
	}
	return e.relatorio.anotarComentarios(t, cs), nil
}

// lerRespostas faz o mesmo com as respostas de um comentário.
func (e *execucao) lerRespostas(ctx context.Context, t clickup.Tarefa, comentario string) ([]clickup.Comentario, error) {
	rs, err := e.cliente.Respostas(ctx, comentario)
	if err != nil {
		return nil, fmt.Errorf("respostas do comentário: %w", err)
	}
	return e.relatorio.anotarComentarios(t, rs), nil
}

func (r *relatorioImportacao) anotarComentarios(t clickup.Tarefa, cs []clickup.Comentario) []clickup.Comentario {
	for _, c := range cs {
		if c.TinhaCredencial {
			r.retirou(credencialRetirada{Tipo: tipoPreviaComentario, IDExterno: c.ID, Nome: t.Nome, TarefaIDExterno: t.ID})
		}
	}
	return cs
}

// anotarPaginas registra as páginas do Doc com credencial no texto ou no nome (o do Doc vai no de cada página).
func (r *relatorioImportacao) anotarPaginas(d clickup.Doc, ps []clickup.PaginaDoc) {
	tarefa := ""
	if d.Pai.Tipo == clickup.PaiTarefa {
		tarefa = string(d.Pai.ID)
	}
	for _, p := range ps {
		if d.TinhaCredencial || p.TinhaCredencial {
			r.retirou(credencialRetirada{Tipo: tipoMapaPaginaDoc, IDExterno: string(p.ID),
				Nome: strings.TrimSuffix(nomeDaPaginaDoc(d.Nome, p.Nome), ".md"), TarefaIDExterno: tarefa})
		}
	}
}

// anotarMeta registra a meta, ou a pasta de metas, que trazia credencial.
func (r *relatorioImportacao) anotarMeta(id, nome string, tinha bool) {
	if tinha {
		r.retirou(credencialRetirada{Tipo: tipoMapaMeta, IDExterno: id, Nome: nome})
	}
}

// anotarTempo registra o lançamento com credencial na descrição, pelo nome da tarefa dele.
func (r *relatorioImportacao) anotarTempo(l clickup.LancamentoTempo) {
	if l.TinhaCredencial {
		r.retirou(credencialRetirada{Tipo: tipoMapaTempo, IDExterno: string(l.ID), Nome: l.Tarefa.Nome, TarefaIDExterno: l.Tarefa.ID})
	}
}

// limpo é o texto que o NM já tinha sem o valor das credenciais.
func (e *execucao) limpo(texto string) string {
	limpo, _ := e.cliente.Mascarar(texto)
	return limpo
}

// semCredencial limpa a tarefa de uma importação antiga, que vai ao histórico como o "antes". A descrição com credencial
// vira um bloco só: o rótulo pode estar num bloco e a senha no seguinte.
func semCredencial(m *clickup.Mascarado, t db.Tarefa) db.Tarefa {
	t.Descricao, _ = m.Mascarar(t.Descricao)
	var d DescricaoRica
	if json.Unmarshal(t.DescricaoRica, &d) != nil {
		return t
	}
	if limpa, tinha := m.MascararCorpo(t.Descricao, textoDaDescricao(&d)); tinha {
		t.DescricaoRica, _ = json.Marshal(DescricaoRica{Blocos: []BlocoDescricao{{ID: "b1", Tipo: "paragrafo", Texto: limpa}}})
	}
	return t
}

// valorSemCredencial limpa o valor de campo de texto pela mesma regra da leitura; os outros tipos voltam como estão.
func valorSemCredencial(m *clickup.Mascarado, c CampoPersonalizado, valor []byte) []byte {
	var texto string
	if (c.Tipo != TipoCampoTexto && c.Tipo != TipoCampoTextoLongo) || json.Unmarshal(valor, &texto) != nil {
		return valor
	}
	limpo, tinha := m.MascararValor(c.Nome, texto)
	if tinha {
		valor, _ = json.Marshal(limpo)
	}
	return valor
}
