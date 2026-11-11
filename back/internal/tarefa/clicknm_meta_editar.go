package tarefa

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// EdicaoMeta é o corpo do editarMeta; null em pastaId, descricao, cor e prazo limpa, campo ausente fica como está.
type EdicaoMeta struct {
	Nome      *string        `json:"nome"`
	PastaID   opcional       `json:"pastaId"`
	Descricao opcional       `json:"descricao"`
	Cor       opcional       `json:"cor"`
	Prazo     opcional       `json:"prazo"`
	Privada   *bool          `json:"privada"`
	DonoIDs   *[]pgtype.UUID `json:"donoIds"`
	Arquivada *bool          `json:"arquivada"`
}

func (e EdicaoMeta) vazia() bool {
	return e.Nome == nil && !e.PastaID.presente && !e.Descricao.presente && !e.Cor.presente && !e.Prazo.presente &&
		e.Privada == nil && e.DonoIDs == nil && e.Arquivada == nil
}

// parametros confere a edição e monta o UPDATE.
func (e EdicaoMeta) parametros(tenant, id pgtype.UUID) (db.EditarMetaParams, error) {
	p := db.EditarMetaParams{TenantID: tenant, ID: id, Nome: textoDe(e.Nome), Privada: boolDe(e.Privada), Arquivar: boolDe(e.Arquivada)}
	if e.vazia() {
		return p, errCorpoVazioMeta
	}
	prazo, err := conferirMeta(e.Nome, e.Descricao.valor, e.Cor.valor, e.Prazo.valor)
	if err != nil {
		return p, err
	}
	if e.PastaID.presente && !uuidOpcional(e.PastaID.valor, &p.PastaID) {
		return p, regraCampoMeta("Pasta inválida", "pastaId")
	}
	p.MudarPasta, p.MudarPrazo, p.MudarCor, p.Prazo = e.PastaID.presente, e.Prazo.presente, e.Cor.presente, prazo
	p.Cor = textoDe(e.Cor.valor)
	if e.Descricao.presente {
		p.Descricao = pgtype.Text{String: ouPadrao(e.Descricao.valor, ""), Valid: true}
	}
	return p, nil
}

// EditarMeta muda os dados, os donos ou arquiva; só os donos, quem criou, o gestor e o admin (os outros = 403).
func EditarMeta(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, id pgtype.UUID, e EdicaoMeta) (Meta, error) {
	p, err := e.parametros(quem.TenantID, id)
	if err != nil {
		return Meta{}, err
	}
	if e.DonoIDs != nil {
		if err := conferirDonos(ctx, d, quem.TenantID, *e.DonoIDs); err != nil {
			return Meta{}, err
		}
	}
	var m db.Meta
	err = eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := metaParaMexer(ctx, q, quem, id); err != nil {
			return err
		}
		if m, err = q.EditarMeta(ctx, p); err != nil {
			return metaSumiu(campoDaFK(fmt.Errorf("editar meta: %w", err), "pastaId"))
		}
		if e.DonoIDs == nil {
			return nil
		}
		return trocarDonos(ctx, q, quem.TenantID, id, *e.DonoIDs)
	})
	if err != nil {
		return Meta{}, err
	}
	// Monta pela linha gravada: quem tirou a si dos donos da privada ainda recebe a resposta da edição.
	ms, err := montarMetas(ctx, b, d, quem, []db.Meta{m}, false)
	if err != nil {
		return Meta{}, err
	}
	return ms[0], nil
}

func metaSumiu(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMetaNaoEncontrada
	}
	return err
}

func editarMetaHTTP(b Transacional, d Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idMetaDoCaminho(w, r, tituloMetaSumiu)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := metaParaMexer(r.Context(), db.New(b), quem, id); err != nil {
			falharMeta(w, r, "ver meta", err)
			return
		}
		var e EdicaoMeta
		if err := lerCorpo(r, &e); err != nil {
			recusarCorpo(w, err)
			return
		}
		m, err := EditarMeta(r.Context(), b, d, quem, id, e)
		responderMeta(w, r, "editar meta", http.StatusOK, m, err)
	}
}
