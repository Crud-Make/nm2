package tempo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// errChaveDeOutraPessoa recusa a Idempotency-Key que outra pessoa já usou na tarefa: devolver o lançamento dela vazaria.
var errChaveDeOutraPessoa = &tarefa.ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: "A Idempotency-Key já foi usada por outra pessoa"}

// NovoTempo é o lançamento manual já conferido; Usuario inválido (zero) = quem lança.
type NovoTempo struct {
	Inicio, Fim time.Time
	DuracaoSeg  int32
	Faturavel   bool
	Notas       pgtype.Text
	Tags        []string
	Usuario     pgtype.UUID
	Chave       pgtype.UUID
}

// LancarTempo grava o lançamento manual com o histórico e o tempo.lancado.v1; por outra pessoa só o gestor ou o admin,
// e ela tem que ser da equipe. A mesma Idempotency-Key na tarefa devolve o já lançado,
// só a quem o lançou.
func LancarTempo(ctx context.Context, b tarefa.Transacional, d tarefa.Donos, quem sessao.Identidade, tarefaID pgtype.UUID, n NovoTempo) (LancamentoTempo, error) {
	if _, err := tarefa.TarefaVisivel(ctx, b, quem, tarefaID); err != nil {
		return LancamentoTempo{}, err
	}
	if err := conferirDonoDoTempo(ctx, d, quem, &n.Usuario); err != nil {
		return LancamentoTempo{}, err
	}
	p := db.LancarTempoParams{TenantID: quem.TenantID, TarefaID: tarefaID, UsuarioID: n.Usuario,
		Inicio: pgtype.Timestamptz{Time: n.Inicio, Valid: true}, Fim: pgtype.Timestamptz{Time: n.Fim, Valid: true},
		DuracaoSeg: n.DuracaoSeg, Faturavel: n.Faturavel, Notas: n.Notas, Tags: semTagsNulas(n.Tags),
		CriadoPor: quem.UsuarioID, ChaveIdempotencia: n.Chave}
	var l db.TempoLancamento
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		if l, err = db.New(tx).LancarTempo(ctx, p); err != nil {
			return err
		}
		return registrarTempo(ctx, tx, quem, tarefaID, nil, &l, true)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		l, err = db.New(b).TempoPorChave(ctx, db.TempoPorChaveParams{TenantID: quem.TenantID, TarefaID: tarefaID, ChaveIdempotencia: n.Chave})
		if err == nil && l.CriadoPor != quem.UsuarioID {
			return LancamentoTempo{}, errChaveDeOutraPessoa
		}
	}
	if err != nil {
		return LancamentoTempo{}, fmt.Errorf("lançar tempo: %w", err)
	}
	return montarLancamento(ctx, d, quem.TenantID, l)
}

// conferirDonoDoTempo põe quem lança como dono quando não veio ninguém; outra pessoa exige gestor (403) e ser da
// equipe (422).
func conferirDonoDoTempo(ctx context.Context, d tarefa.Donos, quem sessao.Identidade, usuario *pgtype.UUID) error {
	if !usuario.Valid || *usuario == quem.UsuarioID {
		*usuario = quem.UsuarioID
		return nil
	}
	if !quem.Papel.Alcanca(sessao.Gestor) {
		return ErrSoGestorTempo
	}
	nomes, err := d.Nomes(ctx, quem.TenantID, []pgtype.UUID{*usuario})
	if err != nil {
		return fmt.Errorf("conferir pessoa do lançamento: %w", err)
	}
	if _, ok := nomes[*usuario]; !ok {
		return tarefa.RecusaDoCampo("A pessoa não é da equipe", "usuarioId")
	}
	return nil
}

func semTagsNulas(ts []string) []string {
	if ts == nil {
		return []string{}
	}
	return ts
}

type corpoLancarTempo struct {
	Duracao   *string    `json:"duracao"`
	Inicio    *time.Time `json:"inicio"`
	Fim       *time.Time `json:"fim"`
	Notas     *string    `json:"notas"`
	Tags      []string   `json:"tags"`
	Faturavel *bool      `json:"faturavel"`
	UsuarioID *string    `json:"usuarioId"`
}

// novo confere o formato (400) e as regras (422 com o campo).
func (c corpoLancarTempo) novo(agora time.Time) (NovoTempo, error) {
	var n NovoTempo
	if (c.Duracao != nil && c.Inicio != nil && c.Fim != nil) || !tarefa.UUIDOpcional(c.UsuarioID, &n.Usuario) {
		return n, tarefa.ErrPedidoInvalido
	}
	var err error
	if n.Inicio, n.Fim, n.DuracaoSeg, err = intervalo(c.Duracao, c.Inicio, c.Fim, agora); err != nil {
		return n, err
	}
	if n.Notas, err = notasDoTempo(c.Notas); err != nil {
		return n, err
	}
	if n.Tags, err = tagsDoTempo(c.Tags); err != nil {
		return n, err
	}
	n.Faturavel = c.Faturavel != nil && *c.Faturavel
	return n, nil
}

func lancarTempoHTTP(b tarefa.Transacional, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefa.TarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		chave, ok := tarefa.ChaveValidaOuRecusa(w, r)
		if !ok {
			return
		}
		var c corpoLancarTempo
		if err := tarefa.LerCorpo(r, &c); err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		n, err := c.novo(time.Now())
		if err == nil {
			n.Chave = chave
			var l LancamentoTempo
			if l, err = LancarTempo(r.Context(), b, d, quem, id, n); err == nil {
				tarefa.Responder(w, http.StatusCreated, l)
				return
			}
		}
		falharTempo(w, r, "lançar tempo", err)
	}
}
