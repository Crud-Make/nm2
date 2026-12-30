package importada

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// demandaNoNM é o que a demanda tem além da tarefa: a de cima, as ligadas, os checklists, as subtarefas e os campos (spec
// 116, item 10). O que acaba em DeFora é quantos não couberam. ImportadaEm vem no lugar de CriadaEm quando o NM só sabe
// quando a tarefa entrou nele.
type demandaNoNM struct {
	CriadaEm                      *time.Time      `json:"criadaEm,omitempty"`
	ImportadaEm                   *time.Time      `json:"importadaEm,omitempty"`
	Inicio                        *time.Time      `json:"inicio,omitempty"`
	ConcluidaEm                   *time.Time      `json:"concluidaEm,omitempty"`
	TarefaDeCima                  *ligadaNoNM     `json:"tarefaDeCima,omitempty"`
	Etiquetas                     []string        `json:"etiquetas"`
	Dependencias                  []ligadaNoNM    `json:"dependencias"`
	DependenciasDeFora            int             `json:"dependenciasDeFora,omitempty"`
	Checklists                    []checklistNoNM `json:"checklists"`
	ItensDeChecklistDeFora        int             `json:"itensDeChecklistDeFora,omitempty"`
	Subtarefas                    []subtarefaNoNM `json:"subtarefas"`
	SubtarefasDeFora              int             `json:"subtarefasDeFora,omitempty"`
	Campos                        []campoNoNM     `json:"campos"`
	CamposDeFora                  int             `json:"camposDeFora,omitempty"`
	ComentariosDeSubtarefasDeFora int             `json:"comentariosDeSubtarefasDeFora,omitempty"`
}

// leitor lê as partes de uma tarefa com a visão de quem pede; todas descontam da mesma cota. travados são os clientes que
// ele não pode ver, vazio para a direção.
type leitor struct {
	pool     *pgxpool.Pool
	quem     sessao.Identidade
	travados []pgtype.UUID
	cota     cotaDeTexto
}

// demanda põe na tarefa o que é dela e o que está ligado a ela. Na cota, primeiro o que já saía antes da spec 116
// (comentários, anexos e histórico dela), depois as ligadas, os checklists, as subtarefas e os campos; os comentários das
// subtarefas, os textos mais longos, por último.
func (l *leitor) demanda(ctx context.Context, t *tarefaNoNM) error {
	subs, err := db.New(l.pool).SubtarefasDaTarefa(ctx, db.SubtarefasDaTarefaParams{TenantID: l.quem.TenantID, TarefaID: t.id,
		Travados: l.travados, VePrivado: tarefa.PodeVerPrivado(l.quem.Papel), UsuarioID: l.quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("subtarefas da tarefa: %w", err)
	}
	dela, dasSubs, err := l.comentarios(ctx, t.id, subs)
	if err != nil {
		return err
	}
	t.Comentarios, t.ComentariosAntigosDeFora = maisRecentes(dela, &l.cota, lerComentario)
	if err := l.anexosEHistorico(ctx, t); err != nil {
		return err
	}
	if err := l.ligadas(ctx, t); err != nil {
		return err
	}
	if err := l.datas(ctx, t); err != nil {
		return err
	}
	ficha, err := tarefa.VerTarefaCompleta(ctx, l.pool, l.quem, t.id)
	if err != nil {
		return fmt.Errorf("ficha da tarefa: %w", err)
	}
	t.Etiquetas = make([]string, len(ficha.Tags))
	for i, g := range ficha.Tags {
		t.Etiquetas[i] = conhecimento.MascararCredenciais(g.Nome)
	}
	t.Checklists, t.ItensDeChecklistDeFora = l.checklists(ficha.Checklists)
	t.Subtarefas, t.SubtarefasDeFora = queCabem(subs, &l.cota, lerSubtarefa)
	if err := l.campos(ctx, t, ficha.Campos, subs); err != nil {
		return err
	}
	das, fora := maisRecentes(dasSubs, &l.cota, lerComentario)
	t.Comentarios, t.ComentariosDeSubtarefasDeFora = append(t.Comentarios, das...), fora
	slices.SortFunc(t.Comentarios, func(a, b comentarioNoNM) int { return a.N - b.N })
	return nil
}

// datas põe quando a tarefa foi criada, começou e foi concluída; a data que é só a hora da importação não sai como a do fato.
func (l *leitor) datas(ctx context.Context, t *tarefaNoNM) error {
	d, err := db.New(l.pool).DatasDaTarefa(ctx, db.DatasDaTarefaParams{TenantID: l.quem.TenantID, ID: t.id})
	if err != nil {
		return fmt.Errorf("datas da tarefa: %w", err)
	}
	t.CriadaEm, t.Inicio, t.ConcluidaEm = tarefa.Instante(d.CriadaEm), tarefa.Instante(d.Inicio), tarefa.Instante(d.ConcluidaEm)
	if !d.DaImportacao {
		return nil
	}
	t.CriadaEm, t.ImportadaEm = nil, t.CriadaEm
	if t.ConcluidaEm != nil && t.ConcluidaEm.Equal(*t.ImportadaEm) {
		t.ConcluidaEm = nil
	}
	return nil
}

// queCabem lê, na ordem, até maxItensDaTarefa linhas que cabem inteiras na cota e diz quantas ficaram de fora; depois da
// primeira que não cabe, nenhuma entra.
func queCabem[L, T any](linhas []L, cota *cotaDeTexto, ler func(L) (item T, texto string)) ([]T, int) {
	itens := []T{}
	for _, l := range linhas[:min(len(linhas), maxItensDaTarefa)] {
		item, texto := ler(l)
		if !cota.cabe(texto) {
			break
		}
		itens = append(itens, item)
	}
	return itens, len(linhas) - len(itens)
}

// mascararCom mascara o texto com o rótulo na frente, que pode ser o que diz que ele é credencial, e devolve só o texto.
func mascararCom(rotulo, texto string) string {
	inicio := conhecimento.MascararCredenciais(rotulo) + ": "
	return strings.TrimPrefix(conhecimento.MascararCredenciais(inicio+texto), inicio)
}
