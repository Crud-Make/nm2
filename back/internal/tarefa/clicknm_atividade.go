package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// atividadeMax é o lista-max do GET de atividade.
const atividadeMax = 50

var filtrosAtividade = map[string]bool{"tudo": true, "comentarios": true, "historico": true}

// HistoricoTarefa é o schema HistoricoTarefa: uma mudança de campo.
type HistoricoTarefa struct {
	ID     string          `json:"id"`
	Campo  string          `json:"campo"`
	Antes  json.RawMessage `json:"antes,omitempty"`
	Depois json.RawMessage `json:"depois,omitempty"`
	Autor  *Responsavel    `json:"autor,omitempty"`
	Fonte  string          `json:"fonte"`
	Em     time.Time       `json:"em"`
}

// ItemAtividade é o schema ItemAtividade: um comentário ou uma mudança.
type ItemAtividade struct {
	Tipo       string            `json:"tipo"`
	Em         time.Time         `json:"em"`
	Comentario *ComentarioTarefa `json:"comentario,omitempty"`
	Historico  *HistoricoTarefa  `json:"historico,omitempty"`
}

// PaginaAtividade é a resposta do GET: até 50, e se há mais antigos.
type PaginaAtividade struct {
	Itens   []ItemAtividade `json:"itens"`
	TemMais bool            `json:"temMais"`
}

// Atividade junta comentários e histórico, do mais novo para o mais velho. O cursor do contrato é só o instante: a
// página não corta um instante ao meio (as linhas de uma mesma escrita têm o mesmo em), e a próxima pede antesDe = o
// em do último item.
func Atividade(ctx context.Context, b Banco, d Donos, quem sessao.Identidade, tarefa pgtype.UUID, filtro string, antesDe pgtype.Timestamptz) (PaginaAtividade, error) {
	if _, err := tarefaVisivel(ctx, b, quem, tarefa); err != nil {
		return PaginaAtividade{}, err
	}
	p := db.AtividadeDaTarefaParams{TenantID: quem.TenantID, TarefaID: tarefa, Filtro: filtro, AntesEm: antesDe, Limite: atividadeMax + 1}
	if antesDe.Valid {
		p.AntesID = pgtype.UUID{Valid: true} // o uuid zero: (em, id) < (antesDe, 0) é em < antesDe
	}
	ls, err := db.New(b).AtividadeDaTarefa(ctx, p)
	if err != nil {
		return PaginaAtividade{}, fmt.Errorf("atividade da tarefa: %w", err)
	}
	ls, temMais := cortarPagina(ls)
	if err := mascararRefs(ctx, b, quem, ls); err != nil {
		return PaginaAtividade{}, err
	}
	var cs []db.ComentariosDaTarefaRow
	for _, l := range ls {
		if l.Tipo == "comentario" {
			cs = append(cs, comentarioDaAtividade(l))
		}
	}
	e, err := carregarExtras(ctx, b, d, quem.TenantID, tarefa, cs)
	if err != nil {
		return PaginaAtividade{}, err
	}
	itens := make([]ItemAtividade, 0, len(ls))
	for _, l := range ls {
		itens = append(itens, itemDaAtividade(e, tarefa, l))
	}
	return PaginaAtividade{Itens: itens, TemMais: temMais}, nil
}

// cortarPagina fica com 50; se a 51ª tem o mesmo instante da 50ª, tira esse instante inteiro da página (ele vem na
// próxima), a não ser que a página toda seja dele.
func cortarPagina(ls []db.AtividadeDaTarefaRow) ([]db.AtividadeDaTarefaRow, bool) {
	if len(ls) <= atividadeMax {
		return ls, false
	}
	ultimo := ls[atividadeMax].Em.Time
	corte := atividadeMax
	for corte > 0 && ls[corte-1].Em.Time.Equal(ultimo) {
		corte--
	}
	if corte == 0 {
		corte = atividadeMax
	}
	return ls[:corte], true
}

func comentarioDaAtividade(l db.AtividadeDaTarefaRow) db.ComentariosDaTarefaRow {
	return db.ComentariosDaTarefaRow{ID: l.ID, PaiID: l.PaiID, AutorID: l.AutorID, AutorNome: l.AutorNome, Texto: l.Texto,
		Mencionados: l.Mencionados, AtribuidoA: l.AtribuidoA, ResolvidoEm: l.ResolvidoEm, ResolvidoPor: l.ResolvidoPor,
		EditadoEm: l.EditadoEm, CriadoEm: l.Em}
}

func itemDaAtividade(e extrasDosComentarios, tarefa pgtype.UUID, l db.AtividadeDaTarefaRow) ItemAtividade {
	it := ItemAtividade{Tipo: l.Tipo, Em: l.Em.Time}
	if l.Tipo == "comentario" {
		c := e.comentario(tarefa, comentarioDaAtividade(l))
		it.Comentario = &c
		return it
	}
	it.Historico = &HistoricoTarefa{ID: l.ID.String(), Campo: l.Campo.String, Antes: l.Antes, Depois: l.Depois,
		Autor: responsavel(l.AutorID, l.AutorNome), Fonte: l.Fonte.String, Em: l.Em.Time}
	return it
}

func atividadeHTTP(b Banco, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		filtro := r.URL.Query().Get("filtro")
		if filtro == "" {
			filtro = "tudo"
		}
		var antesDe pgtype.Timestamptz
		if s := r.URL.Query().Get("antesDe"); !filtrosAtividade[filtro] || (s != "" && !prazoDe(s, &antesDe)) {
			sessao.Problema(w, http.StatusBadRequest, "Filtro ou cursor inválido")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		p, err := Atividade(r.Context(), b, d, quem, id, filtro, antesDe)
		if err != nil {
			falharConversa(w, r, "atividade da tarefa", err)
			return
		}
		responder(w, http.StatusOK, p)
	}
}
