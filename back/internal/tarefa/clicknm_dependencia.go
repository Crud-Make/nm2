package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Dependencia é "espera espera por esperaPor"; Campo é o do corpo, para o 422.
type Dependencia struct {
	Espera, EsperaPor pgtype.UUID
	Campo             string
}

// LigarDependencia grava a dependência com a árvore e a tarefa que espera travadas, para o ciclo ser conferido sem
// corrida (ciclo = 422 no campo do corpo); repetir não duplica. Cada ponta ganha a linha de histórico dela.
func LigarDependencia(ctx context.Context, b Transacional, quem sessao.Identidade, tarefa pgtype.UUID, dep Dependencia) (Ficha, error) {
	outra := dep.EsperaPor
	if outra == tarefa {
		outra = dep.Espera
	}
	if _, err := outraVisivel(ctx, b, quem, outra, dep.Campo); err != nil {
		return Ficha{}, err
	}
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := travarArvore(ctx, q, quem.TenantID); err != nil {
			return err
		}
		if _, err := travarTarefa(ctx, q, quem.TenantID, dep.Espera); err != nil {
			return err
		}
		ciclo, err := q.DependenciaFariaCiclo(ctx, db.DependenciaFariaCicloParams{TenantID: quem.TenantID, TarefaID: dep.Espera, EsperaPorID: dep.EsperaPor})
		if err != nil {
			return fmt.Errorf("conferir ciclo: %w", err)
		}
		if ciclo {
			return recusaDoCampo("A dependência fecharia um ciclo", dep.Campo)
		}
		n, err := q.CriarDependencia(ctx, db.CriarDependenciaParams{TenantID: quem.TenantID, TarefaID: dep.Espera, EsperaPorID: dep.EsperaPor})
		if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23514" {
			return recusaDoCampo("A tarefa não pode esperar por ela mesma", dep.Campo)
		}
		if err != nil || n == 0 {
			return embrulhar("criar dependência", err)
		}
		return historicoDaDependencia(ctx, tx, quem, dep, true)
	})
	if err != nil {
		return Ficha{}, err
	}
	return VerTarefaCompleta(ctx, b, quem, tarefa)
}

// DesligarDependencia apaga a dependência nos dois sentidos; não existir não é erro. Com a outra ponta numa tarefa que
// a pessoa não vê, a transação volta e é 404, como no ligar.
func DesligarDependencia(ctx context.Context, b Transacional, quem sessao.Identidade, tarefa, outra pgtype.UUID) error {
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		for _, dep := range []Dependencia{{Espera: tarefa, EsperaPor: outra}, {Espera: outra, EsperaPor: tarefa}} {
			n, err := q.ApagarDependencia(ctx, db.ApagarDependenciaParams{TenantID: quem.TenantID, TarefaID: dep.Espera, EsperaPorID: dep.EsperaPor})
			if err != nil {
				return fmt.Errorf("apagar dependência: %w", err)
			}
			if n == 0 {
				continue
			}
			if _, err := tarefaVisivel(ctx, tx, quem, outra); err != nil {
				return err
			}
			if err := historicoDaDependencia(ctx, tx, quem, dep, false); err != nil {
				return err
			}
		}
		return nil
	})
}

// historicoDaDependencia grava "esperaPor" na que espera e "bloqueia" na outra; ligar põe o valor no depois.
func historicoDaDependencia(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, dep Dependencia, ligar bool) error {
	espera, err := refDe(ctx, tx, quem.TenantID, dep.Espera)
	if err != nil {
		return err
	}
	esperaPor, err := refDe(ctx, tx, quem.TenantID, dep.EsperaPor)
	if err != nil {
		return err
	}
	if err := gravarHistorico(ctx, tx, quem.TenantID, dep.Espera, quem.UsuarioID, fonteDe(ctx, quem), mudancaDaLigacao(campoEsperaPor, esperaPor, ligar)); err != nil {
		return err
	}
	return gravarHistorico(ctx, tx, quem.TenantID, dep.EsperaPor, quem.UsuarioID, fonteDe(ctx, quem), mudancaDaLigacao(campoBloqueia, espera, ligar))
}

func mudancaDaLigacao(campo string, ref refTarefa, ligar bool) Mudanca {
	if ligar {
		return Mudanca{Campo: campo, Depois: ref}
	}
	return Mudanca{Campo: campo, Antes: ref}
}

// embrulhar devolve nil sem erro e o erro com o contexto no resto.
func embrulhar(onde string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", onde, err)
}

type corpoDependencia struct {
	EsperaPorID *string `json:"esperaPorId"`
	BloqueiaID  *string `json:"bloqueiaId"`
}

// dependencia lê um e só um dos dois campos (400 no resto).
func (c corpoDependencia) dependencia(tarefa pgtype.UUID) (Dependencia, bool) {
	var outra pgtype.UUID
	switch {
	case c.EsperaPorID != nil && c.BloqueiaID == nil && outra.Scan(*c.EsperaPorID) == nil:
		return Dependencia{Espera: tarefa, EsperaPor: outra, Campo: "esperaPorId"}, true
	case c.BloqueiaID != nil && c.EsperaPorID == nil && outra.Scan(*c.BloqueiaID) == nil:
		return Dependencia{Espera: outra, EsperaPor: tarefa, Campo: "bloqueiaId"}, true
	}
	return Dependencia{}, false
}

func criarDependenciaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c corpoDependencia
		err := lerCorpo(r, &c)
		dep, valida := c.dependencia(id)
		if err != nil || !valida {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		t, err := LigarDependencia(r.Context(), b, quem, id, dep)
		if err != nil {
			falharConversa(w, r, "ligar dependência", err)
			return
		}
		responder(w, http.StatusCreated, t)
	}
}

func apagarDependenciaHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := tarefaVisivelDoCaminho(w, r, b)
		if !ok {
			return
		}
		var outra pgtype.UUID
		quem, _ := sessao.Ler(r.Context())
		if outra.Scan(r.PathValue("outraId")) == nil {
			if err := DesligarDependencia(r.Context(), b, quem, id, outra); err != nil {
				falharConversa(w, r, "desligar dependência", err)
				return
			}
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
