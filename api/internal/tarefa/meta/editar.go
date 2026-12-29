package meta

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// EdicaoMeta é o corpo do editarMeta; null em pastaId, descricao, cor e prazo limpa, campo ausente fica como está.
type EdicaoMeta struct {
	Nome      *string         `json:"nome"`
	PastaID   tarefa.Opcional `json:"pastaId"`
	Descricao tarefa.Opcional `json:"descricao"`
	Cor       tarefa.Opcional `json:"cor"`
	Prazo     tarefa.Opcional `json:"prazo"`
	Privada   *bool           `json:"privada"`
	DonoIDs   *[]pgtype.UUID  `json:"donoIds"`
	Arquivada *bool           `json:"arquivada"`
}

func (e EdicaoMeta) vazia() bool {
	return e.Nome == nil && !e.PastaID.Presente && !e.Descricao.Presente && !e.Cor.Presente && !e.Prazo.Presente &&
		e.Privada == nil && e.DonoIDs == nil && e.Arquivada == nil
}

// parametros confere a edição e monta o UPDATE.
func (e EdicaoMeta) parametros(tenant, id pgtype.UUID) (db.EditarMetaParams, error) {
	p := db.EditarMetaParams{TenantID: tenant, ID: id, Nome: tarefa.TextoDe(e.Nome), Privada: tarefa.BoolDe(e.Privada), Arquivar: tarefa.BoolDe(e.Arquivada)}
	if e.vazia() {
		return p, errCorpoVazioMeta
	}
	prazo, err := conferirMeta(e.Nome, e.Descricao.Valor, e.Cor.Valor, e.Prazo.Valor)
	if err != nil {
		return p, err
	}
	if e.PastaID.Presente && !tarefa.UUIDOpcional(e.PastaID.Valor, &p.PastaID) {
		return p, regraCampoMeta("Pasta inválida", "pastaId")
	}
	p.MudarPasta, p.MudarPrazo, p.MudarCor, p.Prazo = e.PastaID.Presente, e.Prazo.Presente, e.Cor.Presente, prazo
	p.Cor = tarefa.TextoDe(e.Cor.Valor)
	if e.Descricao.Presente {
		p.Descricao = pgtype.Text{String: ouPadrao(e.Descricao.Valor, ""), Valid: true}
	}
	return p, nil
}

// EditarMeta muda os dados, os donos ou arquiva; só os donos, quem criou, o gestor e o admin (os outros = 403).
func EditarMeta(ctx context.Context, b tarefa.Transacional, d tarefa.Donos, quem sessao.Identidade, id pgtype.UUID, e EdicaoMeta) (tarefa.Meta, error) {
	p, err := e.parametros(quem.TenantID, id)
	if err != nil {
		return tarefa.Meta{}, err
	}
	if e.DonoIDs != nil {
		if err := conferirDonos(ctx, d, quem.TenantID, *e.DonoIDs); err != nil {
			return tarefa.Meta{}, err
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
		return tarefa.Meta{}, err
	}
	// Monta pela linha gravada: quem tirou a si dos donos da privada ainda recebe a resposta da edição.
	ms, err := tarefa.MontarMetas(ctx, b, d, quem, []db.Meta{m}, false)
	if err != nil {
		return tarefa.Meta{}, err
	}
	return ms[0], nil
}

func metaSumiu(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrMetaNaoEncontrada
	}
	return err
}

func editarMetaHTTP(b tarefa.Transacional, d tarefa.Donos) http.HandlerFunc {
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
		if err := tarefa.LerCorpo(r, &e); err != nil {
			tarefa.RecusarCorpo(w, err)
			return
		}
		m, err := EditarMeta(r.Context(), b, d, quem, id, e)
		responderMeta(w, r, "editar meta", http.StatusOK, m, err)
	}
}
