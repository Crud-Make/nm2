package audiencia

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// CriarTestemunha cadastra a testemunha (cenário 15) com status "não contatada" se nenhum vier; audiência de outro
// escritório é ErrNaoEncontrada (FK composta). A mesma chave devolve a mesma testemunha (cenário 32).
func CriarTestemunha(ctx context.Context, b Banco, id sessao.Identidade, audienciaID pgtype.UUID, f Ficha, chave pgtype.Text) (Testemunha, error) {
	t, err := db.New(b).CriarTestemunha(ctx, db.CriarTestemunhaParams{
		TenantID: id.TenantID, AudienciaID: audienciaID, Nome: f.Nome, Cpf: f.Cpf, Telefone: f.Telefone,
		Endereco: f.Endereco, Email: f.Email, RelacaoComCliente: f.Relacao, OQueConhece: f.OQueConhece,
		Disponibilidade: f.Disponibilidade, FormaParticipacao: f.Forma, Status: f.Status, Observacoes: f.Observacoes,
		ChaveIdempotencia: chave, CriadoPor: id.UsuarioID,
	})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return Testemunha{}, ErrNaoEncontrada
	}
	if err != nil {
		return Testemunha{}, fmt.Errorf("criar testemunha: %w", err)
	}
	return testemunha(t), nil
}

func criarTestemunhaHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		audienciaID, ok := idDoCaminho(w, r, tituloNaoEncontrada)
		if !ok {
			return
		}
		chave, ok := chaveIdempotencia(w, r)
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
		f := Ficha{Status: statusTestemunhaInicial}
		c.aplicar(&f)
		if f.Nome == "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, tituloNomeTestemunha)
			return
		}
		id, _ := sessao.Ler(r.Context())
		t, err := CriarTestemunha(r.Context(), b, id, audienciaID, f, chave)
		switch {
		case errors.Is(err, ErrNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
		case err != nil:
			falhar(w, r, "criar testemunha", err)
		default:
			responder(w, http.StatusCreated, t)
		}
	}
}
