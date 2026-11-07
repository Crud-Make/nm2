package tarefa

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Página pública do formulário (spec 055-F), como a do candidato (spec 048): o token resolve o escritório, não há
// sessão, e despublicado, apagado, inexistente ou de outro escritório dão o mesmo 404.

// formularioPorToken acha o publicado; o token fora do formato nem vai ao banco (mesmo 404 do inexistente).
func formularioPorToken(ctx context.Context, b Banco, token string) (formularioPublicado, error) {
	if bs, err := base64.RawURLEncoding.DecodeString(token); err != nil || len(bs) != 32 {
		return formularioPublicado{}, ErrFormularioNaoEncontrado
	}
	r, err := db.New(b).FormularioPublicadoPorToken(ctx, token)
	if errors.Is(err, pgx.ErrNoRows) {
		return formularioPublicado{}, ErrFormularioNaoEncontrado
	}
	if err != nil {
		return formularioPublicado{}, fmt.Errorf("formulário pelo token: %w", err)
	}
	f := formularioPublicado{tenant: r.TenantID, id: r.ID, lista: r.ListaID, nome: r.Nome, descricao: r.Descricao}
	if err := json.Unmarshal(r.Perguntas, &f.perguntas); err != nil {
		return f, fmt.Errorf("ler perguntas do formulário: %w", err)
	}
	if err := json.Unmarshal(r.Config, &f.config); err != nil {
		return f, fmt.Errorf("ler config do formulário: %w", err)
	}
	return f, nil
}

// VerFormularioPublico devolve só nome, descrição, perguntas sem destino e o texto do botão.
func VerFormularioPublico(ctx context.Context, b Banco, token string) (FormularioPublico, error) {
	f, err := formularioPorToken(ctx, b, token)
	if err != nil {
		return FormularioPublico{}, err
	}
	saida := publico(f.nome, f.descricao, f.perguntas, f.config)
	if saida.Perguntas == nil {
		saida.Perguntas = []PerguntaPublica{}
	}
	return saida, nil
}

// hashDoIP é o sha256 do IP com o id do escritório como sal: o IP puro não é gravado e o mesmo IP em dois escritórios
// não se cruza.
func hashDoIP(tenant pgtype.UUID, ip string) []byte {
	h := sha256.New()
	h.Write(tenant.Bytes[:])
	h.Write([]byte(ip))
	return h.Sum(nil)
}
