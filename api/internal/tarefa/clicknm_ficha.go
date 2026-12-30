package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Ficha é a tarefa completa do painel do ClickNM (schema TarefaCompleta, spec 055-B).
type Ficha struct {
	Tarefa
	SubtarefasDiretas []ItemDaLista   `json:"subtarefasDiretas"`
	Checklists        []Checklist     `json:"checklists"`
	EsperaPor         []ItemDaLista   `json:"esperaPor"`
	Bloqueia          []ItemDaLista   `json:"bloqueia"`
	Relacionadas      []ItemDaLista   `json:"relacionadas"`
	Anexos            []AnexoTarefa   `json:"anexos"`
	TempoEmStatus     []TempoEmStatus `json:"tempoEmStatus"`
	Campos            []ValorCampo    `json:"campos"`
	Tempo             TempoDaTarefa   `json:"tempo"`
	LinkClickUp       string          `json:"linkClickUp,omitempty"`
}

// TempoEmStatus é o tempo somado num status, do histórico (spec 055, item 18).
type TempoEmStatus struct {
	StatusID string `json:"statusId"`
	Segundos int64  `json:"segundos"`
}

// VerTarefaCompleta monta a ficha; tarefa de espaço privado sem acesso é ErrNaoEncontrada. As ligadas que a pessoa não
// vê ficam de fora (dependenciasDaTarefa e relacionadasDaTarefa).
func VerTarefaCompleta(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (Ficha, error) {
	if _, err := TarefaVisivel(ctx, b, quem, id); err != nil {
		return Ficha{}, err
	}
	t, err := verComo(ctx, b, quem, id)
	if err != nil {
		return Ficha{}, err
	}
	f := Ficha{Tarefa: t}
	if f.SubtarefasDiretas, err = subtarefasDiretas(ctx, b, quem, id); err != nil {
		return f, err
	}
	if f.Checklists, err = checklistsDaTarefa(ctx, b, quem.TenantID, id); err != nil {
		return f, err
	}
	if f.EsperaPor, f.Bloqueia, err = dependenciasDaTarefa(ctx, b, quem, id); err != nil {
		return f, err
	}
	if f.Relacionadas, err = relacionadasDaTarefa(ctx, b, quem, id); err != nil {
		return f, err
	}
	if f.Anexos, err = anexosDaTarefa(ctx, b, quem, id); err != nil {
		return f, err
	}
	if f.TempoEmStatus, err = tempoEmStatus(ctx, b, quem.TenantID, t, time.Now()); err != nil {
		return f, err
	}
	if f.Campos, err = camposDaFicha(ctx, b, quem, t); err != nil {
		return f, err
	}
	if f.Tempo, err = SomarTempo(ctx, b, quem.TenantID, id, t.Responsaveis); err != nil {
		return f, err
	}
	f.LinkClickUp, err = linkClickUpDaTarefa(ctx, b, quem.TenantID, id)
	return f, err
}

// linkClickUpDaTarefa abre no ClickUp a tarefa que veio de lá; vazio na que nasceu no NM (spec 102, cenário 20).
func linkClickUpDaTarefa(ctx context.Context, b Banco, tenant, id pgtype.UUID) (string, error) {
	externo, err := db.New(b).IDClickUpDaTarefa(ctx, db.IDClickUpDaTarefaParams{TenantID: tenant, ID: id})
	if err != nil {
		return "", fmt.Errorf("ID do ClickUp da tarefa: %w", err)
	}
	if externo == "" {
		return "", nil
	}
	return urlNoClickUp("", tipoMapaTarefa, externo, ""), nil
}

func subtarefasDiretas(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) ([]ItemDaLista, error) {
	ls, err := db.New(b).SubtarefasDiretas(ctx, db.SubtarefasDiretasParams{TenantID: quem.TenantID, TarefaPaiID: id,
		VePrivado: PodeVerPrivado(quem.Papel), UsuarioID: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("subtarefas diretas: %w", err)
	}
	out := make([]ItemDaLista, 0, len(ls))
	for _, l := range ls {
		out = append(out, ItemDaLista{ID: l.ID.String(), Descricao: l.Descricao, StatusID: IDOuVazio(l.StatusID),
			Responsavel: responsavel(l.ResponsavelID, l.ResponsavelNome), Prioridade: l.Prioridade, Prazo: Instante(l.Prazo), Fatal: l.Fatal})
	}
	return out, nil
}

// tempoEmStatus soma as janelas entre as trocas de statusId do histórico.
func tempoEmStatus(ctx context.Context, b Banco, tenant pgtype.UUID, t Tarefa, agora time.Time) ([]TempoEmStatus, error) {
	ls, err := db.New(b).HistoricoDoStatus(ctx, db.HistoricoDoStatusParams{TenantID: tenant, TarefaID: mustUUID(t.ID)})
	if err != nil {
		return nil, fmt.Errorf("histórico do status: %w", err)
	}
	return somarJanelas(t, len(ls), func(i int) (string, string, time.Time) {
		return textoDoJSON(ls[i].Antes), textoDoJSON(ls[i].Depois), ls[i].Em.Time
	}, agora), nil
}

// somarJanelas: a primeira janela começa na criação, no status de antes da primeira troca (ou no atual, sem troca);
// a última vai até agora. A ordem da resposta é a do primeiro uso de cada status.
func somarJanelas(t Tarefa, n int, linha func(int) (antes, depois string, em time.Time), agora time.Time) []TempoEmStatus {
	atual, desde := t.StatusID, t.CriadaEm
	if n > 0 {
		atual, _, _ = linha(0)
	}
	soma, ordem := map[string]int64{}, []string{}
	somar := func(status string, ate time.Time) {
		if status == "" {
			return
		}
		if _, ok := soma[status]; !ok {
			ordem = append(ordem, status)
		}
		soma[status] += int64(ate.Sub(desde).Seconds())
	}
	for i := range n {
		_, depois, em := linha(i)
		somar(atual, em)
		atual, desde = depois, em
	}
	somar(atual, agora)
	out := make([]TempoEmStatus, 0, len(ordem))
	for _, s := range ordem {
		out = append(out, TempoEmStatus{StatusID: s, Segundos: max(soma[s], 0)})
	}
	return out
}

// textoDoJSON lê o id gravado como string JSON no histórico; vazio ou outro formato = sem status. O nome no lugar do id é
// de status do ClickUp que a lista não tem mais (spec 102, cenário 14): o tempo nele não é de nenhum dos daqui.
func textoDoJSON(b []byte) string {
	var s string
	var id pgtype.UUID
	if json.Unmarshal(b, &s) != nil || id.Scan(s) != nil {
		return ""
	}
	return s
}

func mustUUID(s string) pgtype.UUID {
	var id pgtype.UUID
	_ = id.Scan(s) // o id veio do banco
	return id
}

func verTarefaCompletaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := IDDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		f, err := VerTarefaCompleta(r.Context(), b, quem, id)
		if err != nil {
			falhar(w, r, "ver tarefa completa", err)
			return
		}
		Responder(w, http.StatusOK, f)
	}
}
