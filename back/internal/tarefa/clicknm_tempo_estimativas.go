package tarefa

import (
	"context"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Limites das estimativas no contrato.
const (
	estimativasMax   = 20
	estimativaMinMax = 100000
)

// Estimativa é o item do PUT: os minutos estimados de um responsável.
type Estimativa struct {
	UsuarioID pgtype.UUID
	Minutos   int32
}

// GravarEstimativas troca as estimativas por responsável da tarefa (lista vazia tira todas); quem não é responsável é
// 422 e nada muda. Devolve os totais já com as novas.
func GravarEstimativas(ctx context.Context, b Transacional, quem sessao.Identidade, tarefa pgtype.UUID, itens []Estimativa) (TempoDaTarefa, error) {
	if _, err := tarefaVisivel(ctx, b, quem, tarefa); err != nil {
		return TempoDaTarefa{}, err
	}
	p := db.TrocarEstimativasParams{TenantID: quem.TenantID, TarefaID: tarefa, UsuarioIds: []pgtype.UUID{}, Minutos: []int32{}}
	for _, e := range itens {
		p.UsuarioIds, p.Minutos = append(p.UsuarioIds, e.UsuarioID), append(p.Minutos, e.Minutos)
	}
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		n, err := db.New(tx).TrocarEstimativas(ctx, p)
		if err != nil {
			return fmt.Errorf("trocar estimativas: %w", err)
		}
		if n < int64(len(itens)) {
			return recusaDoCampo("Só os responsáveis da tarefa têm estimativa", "itens")
		}
		return nil
	})
	if err != nil {
		return TempoDaTarefa{}, err
	}
	t, err := Ver(ctx, b, quem.TenantID, tarefa)
	if err != nil {
		return TempoDaTarefa{}, err
	}
	return tempoDaTarefa(ctx, b, quem.TenantID, tarefa, t.Responsaveis)
}

type corpoEstimativas struct {
	Itens *[]struct {
		UsuarioID *string `json:"usuarioId"`
		Minutos   *int32  `json:"minutos"`
	} `json:"itens"`
}

// estimativas confere o formato (400): até 20, sem repetir a pessoa, de 1 a 100000 minutos.
func (c corpoEstimativas) estimativas() ([]Estimativa, bool) {
	if c.Itens == nil || len(*c.Itens) > estimativasMax {
		return nil, false
	}
	out, vistos := make([]Estimativa, 0, len(*c.Itens)), map[pgtype.UUID]bool{}
	for _, i := range *c.Itens {
		var e Estimativa
		if i.UsuarioID == nil || i.Minutos == nil || e.UsuarioID.Scan(*i.UsuarioID) != nil || vistos[e.UsuarioID] {
			return nil, false
		}
		if e.Minutos = *i.Minutos; e.Minutos < 1 || e.Minutos > estimativaMinMax {
			return nil, false
		}
		vistos[e.UsuarioID] = true
		out = append(out, e)
	}
	return out, true
}

func gravarEstimativasHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c corpoEstimativas
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		itens, ok := c.estimativas()
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Estimativas inválidas")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := GravarEstimativas(r.Context(), b, quem, id, itens)
		if err != nil {
			falharTempo(w, r, "gravar estimativas", err)
			return
		}
		responder(w, http.StatusOK, t)
	}
}
