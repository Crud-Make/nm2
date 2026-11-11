package minutas

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// compartilhamentoJSON é o schema Compartilhamento do contrato.
type compartilhamentoJSON struct {
	Com       string      `json:"com"`
	UsuarioID pgtype.UUID `json:"usuarioId"`
	Permissao string      `json:"permissao"`
}

// MarshalJSON omite o usuarioId do compartilhamento com a equipe.
func (c compartilhamentoJSON) MarshalJSON() ([]byte, error) {
	if !c.UsuarioID.Valid {
		return fmt.Appendf(nil, `{"com":%q,"permissao":%q}`, c.Com, c.Permissao), nil
	}
	return fmt.Appendf(nil, `{"com":%q,"usuarioId":%q,"permissao":%q}`, c.Com, c.UsuarioID.String(), c.Permissao), nil
}

// valido: equipe sem usuário, usuário com o id; ver ou editar.
func (c compartilhamentoJSON) valido() bool {
	alvo := (c.Com == "equipe" && !c.UsuarioID.Valid) || (c.Com == "usuario" && c.UsuarioID.Valid)
	return alvo && (c.Permissao == permVer || c.Permissao == permEditar)
}

// errUsuarioAlheio: a FK composta recusou usuário de outro escritório; a rota responde 422.
var errUsuarioAlheio = errors.New("usuario de outro tenant")

// compartilharPasta é o PUT /v1/biblioteca/pastas/{id}/compartilhamentos; só o dono.
func (a *Arquivos) compartilharPasta(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	if _, ok := a.permissaoPasta(w, r, id, soDono); ok {
		a.trocarCompartilhamentos(w, r, id, pgtype.UUID{})
	}
}

// compartilharItem é o PUT /v1/biblioteca/itens/{id}/compartilhamentos; só o dono.
func (a *Arquivos) compartilharItem(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	if _, ok := a.permissaoItem(w, r, id, soDono); ok {
		a.trocarCompartilhamentos(w, r, pgtype.UUID{}, id)
	}
}

// trocarCompartilhamentos troca a lista inteira da pasta ou do item numa transação; lista vazia = só o dono.
func (a *Arquivos) trocarCompartilhamentos(w http.ResponseWriter, r *http.Request, pasta, item pgtype.UUID) {
	var c struct {
		Compartilhamentos []compartilhamentoJSON `json:"compartilhamentos"`
	}
	if !lerJSONEstrito(w, r, &c) {
		return
	}
	if c.Compartilhamentos == nil || len(c.Compartilhamentos) > 100 {
		sessao.Problema(w, http.StatusBadRequest, "compartilhamentos obrigatorio, ate 100")
		return
	}
	for _, s := range c.Compartilhamentos {
		if !s.valido() {
			recusarArquivo(w, "Compartilhamento inválido", "com equipe sem usuarioId, com usuario com o usuarioId; permissao ver ou editar")
			return
		}
	}
	tenant, _ := sessao.TenantID(r.Context())
	err := a.gravarCompartilhamentos(r, tenant, pasta, item, c.Compartilhamentos)
	if errors.Is(err, errUsuarioAlheio) {
		recusarArquivo(w, "Usuário inválido", "compartilhe só com quem é do escritório")
		return
	}
	if err != nil {
		erroInternoArquivo(w, r, "compartilhar", err)
		return
	}
	escreverJSONArquivos(w, http.StatusOK, map[string]any{"compartilhamentos": c.Compartilhamentos})
}

func (a *Arquivos) gravarCompartilhamentos(r *http.Request, tenant, pasta, item pgtype.UUID, lista []compartilhamentoJSON) error {
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		if pasta.Valid {
			err = q.ApagarCompartilhamentosPasta(ctx, db.ApagarCompartilhamentosPastaParams{TenantID: tenant, PastaID: pasta})
		} else {
			err = q.ApagarCompartilhamentosItem(ctx, db.ApagarCompartilhamentosItemParams{TenantID: tenant, ItemID: item})
		}
		if err != nil {
			return fmt.Errorf("apagar compartilhamentos: %w", err)
		}
		p := db.InserirCompartilhamentosParams{TenantID: tenant, PastaID: pasta, ItemID: item}
		for _, s := range lista {
			p.UsuarioIds, p.Permissoes = append(p.UsuarioIds, s.UsuarioID), append(p.Permissoes, s.Permissao)
		}
		if _, err := q.InserirCompartilhamentos(ctx, p); err != nil {
			return fmt.Errorf("gravar compartilhamentos: %w", err)
		}
		return nil
	})
	if violouFK(err) {
		return errUsuarioAlheio
	}
	return err
}
