package tarefa

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/aviso"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Discussão do painel (spec 055-I2): a conversa do card discussao, sem thread, reação nem anexo. Ler, comentar,
// editar e apagar, todos em painel que a pessoa vê (painelVisivel, regra da 055-D); editar e apagar também só o
// autor (404 para os outros).

// ComentarioPainel é o schema ComentarioPainel do contrato.
type ComentarioPainel struct {
	ID             string       `json:"id"`
	VisualizacaoID string       `json:"visualizacaoId"`
	Autor          *Responsavel `json:"autor,omitempty"`
	Texto          string       `json:"texto"`
	Mencionados    []string     `json:"mencionados"`
	EditadoEm      *time.Time   `json:"editadoEm,omitempty"`
	CriadoEm       time.Time    `json:"criadoEm"`
}

// corpoAvisoPainel é neutro: a Central é do escritório inteiro e o painel pode ser privado.
const corpoAvisoPainel = "Abra o painel para ler a discussão."

// comentarioPainelDe monta o schema; as cinco queries da discussão devolvem as mesmas colunas.
func comentarioPainelDe(l db.ComentariosDoPainelRow) ComentarioPainel {
	return ComentarioPainel{ID: l.ID.String(), VisualizacaoID: l.VisualizacaoID.String(), Autor: responsavel(l.AutorID, l.AutorNome),
		Texto: l.Texto, Mencionados: textos(l.Mencionados), EditadoEm: instante(l.EditadoEm), CriadoEm: l.CriadoEm.Time}
}

// comentarioPainelDoAutor lê o comentário de quem está na sessão, com o mesmo painelVisivel do ler e comentar (quem
// perdeu acesso ao espaço privado não edita nem apaga pelo id); de outro autor, de outro tenant, de painel que a
// pessoa não vê ou inexistente é 404.
func comentarioPainelDoAutor(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (db.ComentarioPainelDoAutorRow, error) {
	q := db.New(b)
	c, err := q.ComentarioPainelDoAutor(ctx, db.ComentarioPainelDoAutorParams{TenantID: quem.TenantID, ID: id,
		AutorID: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrComentarioNaoEncontrado
	}
	if err != nil {
		return c, fmt.Errorf("comentário do painel do autor: %w", err)
	}
	if _, err := buscarVisualizacao(ctx, q, quem, c.VisualizacaoID); err != nil {
		return c, err
	}
	return c, nil
}

// avisarMencaoPainel refaz o aviso de menção do painel na Central (um aberto por painel, ref = a visualização) com os
// nomes mencionados nos 50 comentários mais recentes, para a menção nova não apagar a anterior; sem nome, resolve.
func avisarMencaoPainel(ctx context.Context, tx pgx.Tx, d Donos, quem sessao.Identidade, painel pgtype.UUID) error {
	ls, err := db.New(tx).ComentariosDoPainel(ctx, db.ComentariosDoPainelParams{TenantID: quem.TenantID,
		VisualizacaoID: painel, UsuarioID: quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("menções do painel: %w", err)
	}
	var ids []pgtype.UUID
	for i := len(ls) - 1; i >= 0; i-- {
		for _, m := range ls[i].Mencionados {
			if !slices.Contains(ids, m) {
				ids = append(ids, m)
			}
		}
	}
	nomes, err := d.Nomes(ctx, quem.TenantID, ids)
	if err != nil {
		return fmt.Errorf("nomes das menções do painel: %w", err)
	}
	var ns []string
	for _, id := range ids {
		if n, ok := nomes[id]; ok {
			ns = append(ns, n)
		}
	}
	if len(ns) == 0 {
		return aviso.Resolver(ctx, tx, quem.TenantID, aviso.PainelMencao, painel)
	}
	return aviso.Trocar(ctx, tx, aviso.Novo{TenantID: quem.TenantID, Tipo: aviso.PainelMencao, Gravidade: aviso.Informacao,
		Titulo: "Menção na discussão do painel: " + strings.Join(ns, ", "), Corpo: corpoAvisoPainel,
		RefTipo: "visualizacao", RefID: painel})
}
