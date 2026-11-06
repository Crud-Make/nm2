package tarefa

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Campos na criação da tarefa (spec 055-C, item 26): os valores mandados no POST /v1/tarefas e na subtarefa, e o
// obrigatório em vigor na lista de destino, cobrado só na criação do ClickNM (lista ou pai explícitos). A tarefa sem
// lista (tela da 045, Entrada automática), o agente (CriarPeloAgente) e a importação não são cobrados.

const (
	tituloCampoForaDaLista = "Campo não vale nesta lista"
	tituloFaltamCampos     = "Faltam campos obrigatórios"
	maxCamposNaCriacao     = 500
)

type corpoValorNovo struct {
	CampoID string          `json:"campoId"`
	Valor   json.RawMessage `json:"valor"`
}

// valorNovo é um valor mandado na criação, com o id já lido.
type valorNovo struct {
	CampoID pgtype.UUID
	Valor   json.RawMessage
}

// valoresDoCorpo lê os campos[] do corpo: id inválido, repetido ou mais de 500 é 400.
func valoresDoCorpo(cs *[]corpoValorNovo) ([]valorNovo, bool) {
	if cs == nil {
		return nil, true
	}
	if len(*cs) > maxCamposNaCriacao {
		return nil, false
	}
	vs, visto := make([]valorNovo, len(*cs)), map[pgtype.UUID]bool{}
	for i, c := range *cs {
		if vs[i].CampoID.Scan(c.CampoID) != nil || visto[vs[i].CampoID] {
			return nil, false
		}
		visto[vs[i].CampoID], vs[i].Valor = true, c.Valor
	}
	return vs, true
}

// gravarCamposDaNova confere e grava os valores da tarefa recém-criada, na transação da criação: campo fora de vigor
// ou valor inválido é 422 com o campoId; com cobrar, obrigatório sem valor é 422 com os que faltam.
func gravarCamposDaNova(ctx context.Context, tx pgx.Tx, d Donos, quem sessao.Identidade, tarefa, lista pgtype.UUID, vs []valorNovo, cobrar bool) error {
	q := db.New(tx)
	cs, err := camposEmVigor(ctx, q, quem, lista)
	if err != nil {
		return err
	}
	porID := make(map[string]CampoPersonalizado, len(cs))
	for _, c := range cs {
		porID[c.ID] = c.CampoPersonalizado
	}
	preenchidos := map[string]bool{}
	for _, v := range vs {
		c, ok := porID[v.CampoID.String()]
		if !ok {
			return regraCampo(v.CampoID.String(), tituloCampoForaDaLista)
		}
		j, err := valorConferido(ctx, tx, d, quem, tarefa, c, v.Valor)
		if err != nil {
			return err
		}
		if j == nil {
			continue
		}
		if _, err := q.GravarValorCampo(ctx, db.GravarValorCampoParams{TenantID: quem.TenantID, TarefaID: tarefa,
			CampoID: v.CampoID, Valor: j, AtualizadoPor: quem.UsuarioID}); err != nil {
			return fmt.Errorf("gravar valor do campo: %w", err)
		}
		preenchidos[c.ID] = true
	}
	if !cobrar {
		return nil
	}
	return faltamObrigatorios(cs, preenchidos)
}

// faltamObrigatorios: o calculado não entra, porque não aceita valor, nem arquivos, porque a tarefa nova não tem anexo.
func faltamObrigatorios(cs []CampoEmVigor, preenchidos map[string]bool) error {
	var faltam []string
	for _, c := range cs {
		if c.Obrigatorio && !preenchidos[c.ID] && !calculado(c.CampoPersonalizado) && c.Tipo != tipoCampoArquivos {
			faltam = append(faltam, c.ID)
		}
	}
	if len(faltam) == 0 {
		return nil
	}
	return &ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: tituloFaltamCampos, Faltam: faltam}
}
