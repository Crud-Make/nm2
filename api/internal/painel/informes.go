package painel

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/painel/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// informeMax é o maxLength do contrato (Informe.texto) e o CHECK da migration 0217.
const informeMax = 500

var (
	// ErrInformeInvalido é o texto vazio, só com espaços ou acima de 500 caracteres (422).
	ErrInformeInvalido = errors.New("texto do informe inválido")
	// ErrInformeNaoEncontrado é o informe inexistente, já encerrado ou de outro tenant (404).
	ErrInformeNaoEncontrado = errors.New("informe não encontrado")
)

// Informe é o schema Informe do contrato (spec 088).
type Informe struct {
	ID        pgtype.UUID `json:"id"`
	Texto     string      `json:"texto"`
	AutorNome string      `json:"autorNome"`
	CriadoEm  time.Time   `json:"criadoEm"`
}

// ListarInformes devolve os informes ativos do escritório, mais recente primeiro (até 3).
func ListarInformes(ctx context.Context, b Banco, quem sessao.Identidade) ([]Informe, error) {
	linhas, err := db.New(b).ListarInformesAtivos(ctx, quem.TenantID)
	if err != nil {
		return nil, fmt.Errorf("listar informes: %w", err)
	}
	out := make([]Informe, 0, len(linhas))
	for _, l := range linhas {
		out = append(out, Informe{ID: l.ID, Texto: l.Texto, AutorNome: l.AutorNome, CriadoEm: l.CriadoEm.Time})
	}
	return out, nil
}

// CriarInforme grava o recado do admin para a equipe; a mesma chave devolve o mesmo informe.
func CriarInforme(ctx context.Context, b Banco, quem sessao.Identidade, texto string, chave pgtype.UUID) (Informe, error) {
	if strings.TrimSpace(texto) == "" || utf8.RuneCountInString(texto) > informeMax {
		return Informe{}, ErrInformeInvalido
	}
	l, err := db.New(b).CriarInforme(ctx, db.CriarInformeParams{
		TenantID: quem.TenantID, Texto: texto, AutorID: quem.UsuarioID, ChaveIdempotencia: chave,
	})
	if err != nil {
		return Informe{}, fmt.Errorf("criar informe: %w", err)
	}
	return Informe{ID: l.ID, Texto: l.Texto, AutorNome: l.AutorNome, CriadoEm: l.CriadoEm.Time}, nil
}

// EncerrarInforme tira o informe do painel; já encerrado ou de outro tenant é não encontrado.
func EncerrarInforme(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) error {
	n, err := db.New(b).EncerrarInforme(ctx, db.EncerrarInformeParams{
		EncerradoPor: quem.UsuarioID, TenantID: quem.TenantID, ID: id,
	})
	if err != nil {
		return fmt.Errorf("encerrar informe: %w", err)
	}
	if n == 0 {
		return ErrInformeNaoEncontrado
	}
	return nil
}
