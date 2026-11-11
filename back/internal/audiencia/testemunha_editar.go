package audiencia

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// EditarTestemunha muda só os campos que vieram, com a linha travada; vale a última gravação (cenários 16 e 35).
// Testemunha de outro escritório é ErrTestemunhaNaoEncontrada.
func EditarTestemunha(ctx context.Context, pool *pgxpool.Pool, tenantID, id pgtype.UUID, mudar func(*Ficha)) (Testemunha, error) {
	var salva db.TestemunhasAudiencium
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		t, err := q.TravarTestemunha(ctx, db.TravarTestemunhaParams{TenantID: tenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTestemunhaNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("travar testemunha: %w", err)
		}
		f := Ficha{Nome: t.Nome, Status: t.Status, Cpf: t.Cpf, Telefone: t.Telefone, Endereco: t.Endereco, Email: t.Email,
			Relacao: t.RelacaoComCliente, OQueConhece: t.OQueConhece, Disponibilidade: t.Disponibilidade,
			Forma: t.FormaParticipacao, Observacoes: t.Observacoes}
		mudar(&f)
		salva, err = q.SalvarTestemunha(ctx, db.SalvarTestemunhaParams{
			Nome: f.Nome, Cpf: f.Cpf, Telefone: f.Telefone, Endereco: f.Endereco, Email: f.Email,
			RelacaoComCliente: f.Relacao, OQueConhece: f.OQueConhece, Disponibilidade: f.Disponibilidade,
			FormaParticipacao: f.Forma, Status: f.Status, Observacoes: f.Observacoes, TenantID: tenantID, ID: id,
		})
		if err != nil {
			return fmt.Errorf("salvar testemunha: %w", err)
		}
		return nil
	})
	if err != nil {
		return Testemunha{}, err
	}
	return testemunha(salva), nil
}

func editarTestemunhaHTTP(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloTestemunhaNaoEncontrada)
		if !ok {
			return
		}
		var c corpoTestemunha
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		if st, titulo := c.validar(); st != 0 {
			sessao.Problema(w, st, titulo)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		t, err := EditarTestemunha(r.Context(), pool, tenant, id, c.aplicar)
		switch {
		case errors.Is(err, ErrTestemunhaNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, tituloTestemunhaNaoEncontrada)
		case err != nil:
			falhar(w, r, "editar testemunha", err)
		default:
			responder(w, http.StatusOK, t)
		}
	}
}
