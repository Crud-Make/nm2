package tarefa

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Resumo de IA do painel (spec 055-I): o guardado é cache (um por painel); o novo sai da IA fora de transação e só
// grava se o anterior tiver 5 min ou mais.

// ResumoPainel é o resumo guardado como o contrato devolve.
type ResumoPainel struct {
	Texto     string       `json:"texto"`
	GeradoEm  time.Time    `json:"geradoEm"`
	GeradoPor *Responsavel `json:"geradoPor,omitempty"`
}

// ErrResumoCedo é o resumo gerado há menos de 5 min (429); Espera vai no Retry-After.
type ErrResumoCedo struct{ Espera time.Duration }

func (e *ErrResumoCedo) Error() string { return "resumo do painel gerado há pouco" }

// ErrResumoIndisponivel é a IA não configurada, no teto de gasto, recusando ou sem responder (503).
var ErrResumoIndisponivel = errors.New("resumo do painel: IA indisponível")

// painelVisivel lê a visualização que a pessoa vê e confere que é painel; o resto é 404.
func painelVisivel(ctx context.Context, q *db.Queries, quem sessao.Identidade, id pgtype.UUID) (db.Visualizaco, error) {
	v, err := buscarVisualizacao(ctx, q, quem, id)
	if err == nil && v.Tipo != tipoPainel {
		return v, ErrNoNaoEncontrado
	}
	return v, err
}

// leituraDoResumo: no painel do escritório, quem não é gestor nem admin só lê o resumo gerado sem os espaços privados; o
// resto é como não gerado, na leitura e no limite de 5 min.
func leituraDoResumo(quem sessao.Identidade, v db.Visualizaco) db.LerResumoPainelParams {
	return db.LerResumoPainelParams{TenantID: quem.TenantID, VisualizacaoID: v.ID, UsuarioID: quem.UsuarioID,
		SoSemPrivado: lidoPorQuemNaoVe(v) && !PodeVerPrivado(quem.Papel)}
}

// LerResumoPainel devolve o resumo guardado do painel; nil quando ainda não foi gerado (204).
func LerResumoPainel(ctx context.Context, b Banco, d Donos, quem sessao.Identidade, id pgtype.UUID) (*ResumoPainel, error) {
	q := db.New(b)
	v, err := painelVisivel(ctx, q, quem, id)
	if err != nil {
		return nil, err
	}
	l, err := q.LerResumoPainel(ctx, leituraDoResumo(quem, v))
	if semLinha(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("ler resumo do painel: %w", err)
	}
	r := &ResumoPainel{Texto: l.Texto, GeradoEm: l.GeradoEm.Time}
	if d.Nomes != nil && l.GeradoPor.Valid {
		nomes, err := d.Nomes(ctx, quem.TenantID, []pgtype.UUID{l.GeradoPor})
		if err != nil {
			return nil, fmt.Errorf("nome de quem gerou o resumo: %w", err)
		}
		if nome, ok := nomes[l.GeradoPor]; ok {
			r.GeradoPor = &Responsavel{ID: l.GeradoPor.String(), Nome: nome}
		}
	}
	return r, nil
}

// GerarResumoPainel conta os números do painel, pede o resumo à IA fora de transação e o grava no lugar do anterior.
func GerarResumoPainel(ctx context.Context, b Transacional, d Donos, r ResumoIA, quem sessao.Identidade, id pgtype.UUID) (ResumoPainel, error) {
	q := db.New(b)
	v, err := painelVisivel(ctx, q, quem, id)
	if err != nil {
		return ResumoPainel{}, err
	}
	if err := esperaDoResumo(ctx, q, quem, v); err != nil {
		return ResumoPainel{}, err
	}
	n, err := numerosDoPainel(ctx, b, quem, v)
	if err != nil {
		return ResumoPainel{}, err
	}
	texto, err := r.resumir(ctx, quem.TenantID, id, n)
	if err != nil {
		return ResumoPainel{}, err
	}
	g, err := q.GravarResumoPainel(ctx, db.GravarResumoPainelParams{Texto: texto, UsuarioID: quem.UsuarioID,
		TenantID: quem.TenantID, VisualizacaoID: id, LidoEm: n.lidoEm, SemPrivado: lidoPorQuemNaoVe(v)})
	if semLinha(err) {
		// O painel foi lido acima: sem linha aqui é um resumo gerado por um pedido simultâneo.
		if err := esperaDoResumo(ctx, q, quem, v); err != nil {
			return ResumoPainel{}, err
		}
		return ResumoPainel{}, &ErrResumoCedo{Espera: limiteResumo}
	}
	if err != nil {
		return ResumoPainel{}, fmt.Errorf("gravar resumo do painel: %w", err)
	}
	slog.InfoContext(ctx, "clicknm_resumo_painel_gerado", "tenant_id", quem.TenantID.String(), "visualizacao_id", id.String(),
		"usuario_id", quem.UsuarioID.String(), "atrasadas", n.Atrasadas, "contadores", len(n.Contadores))
	return ResumoPainel{Texto: g.Texto, GeradoEm: g.GeradoEm.Time, GeradoPor: geradoPor(ctx, d, quem)}, nil
}

// limiteResumo é o intervalo mínimo entre dois resumos do mesmo painel.
const limiteResumo = 5 * time.Minute

// esperaDoResumo adianta o 429 antes de chamar a IA, pelo liberado_em do guardado.
func esperaDoResumo(ctx context.Context, q *db.Queries, quem sessao.Identidade, v db.Visualizaco) error {
	l, err := q.LerResumoPainel(ctx, leituraDoResumo(quem, v))
	if semLinha(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("ler limite do resumo: %w", err)
	}
	if espera := time.Until(l.LiberadoEm.Time); espera > 0 {
		return &ErrResumoCedo{Espera: espera}
	}
	return nil
}

// geradoPor é quem pediu o resumo, com o nome quando o módulo usuario responde; sem nome, sem o campo.
func geradoPor(ctx context.Context, d Donos, quem sessao.Identidade) *Responsavel {
	if d.Nomes == nil {
		return nil
	}
	nomes, err := d.Nomes(ctx, quem.TenantID, []pgtype.UUID{quem.UsuarioID})
	if err != nil {
		slog.WarnContext(ctx, "clicknm: nome de quem gerou o resumo", "tenant_id", quem.TenantID.String(), "erro", err)
		return nil
	}
	if nome, ok := nomes[quem.UsuarioID]; ok {
		return &Responsavel{ID: quem.UsuarioID.String(), Nome: nome}
	}
	return nil
}
