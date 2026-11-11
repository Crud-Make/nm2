package tarefa

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

const tituloTipoID = "Tipo do escritório só vale para o tipo tarefa"

// NovaClickNM são os campos da tarefa nova no ClickNM (spec 055-B); tudo zero = como na 045.
type NovaClickNM struct {
	ListaID, StatusID, TarefaPaiID, TipoID pgtype.UUID
	DescricaoRica, Recorrencia             []byte
	PrazoComHora                           pgtype.Bool
	EstimativaMin, Pontos                  pgtype.Int4
	Listas
	Campos []valorNovo
	// semObrigatorios não cobra os campos obrigatórios da lista: o envio do formulário (quem responde não os vê).
	semObrigatorios bool
	// prioridadeEscolhida: quem criou mandou a prioridade (o corpo ou a pergunta do formulário); a média escolhida
	// fica no histórico para o triar não a trocar (spec 055-L1).
	prioridadeEscolhida bool
	// valoresDe, quando há, monta os valores a partir dos campos em vigor da lista, lidos uma vez só na gravação.
	valoresDe func(campos map[string]CampoPersonalizado) ([]valorNovo, error)
}

type corpoCriarClickNM struct {
	ListaID        *string           `json:"listaId"`
	StatusID       *string           `json:"statusId"`
	TarefaPaiID    *string           `json:"tarefaPaiId"`
	TipoID         *string           `json:"tipoId"`
	DescricaoRica  *DescricaoRica    `json:"descricaoRica"`
	ResponsavelIDs *[]string         `json:"responsavelIds"`
	ObservadorIDs  *[]string         `json:"observadorIds"`
	TagIDs         *[]string         `json:"tagIds"`
	PrazoComHora   *bool             `json:"prazoComHora"`
	EstimativaMin  *int32            `json:"estimativaMin"`
	Pontos         *int32            `json:"pontos"`
	Recorrencia    *Recorrencia      `json:"recorrencia"`
	Campos         *[]corpoValorNovo `json:"campos"`
}

// clicknm confere os campos novos; devolve o status e o título do erro (400 formato, 422 regra).
func (c corpoCriarClickNM) clicknm() (NovaClickNM, int, string) {
	var n NovaClickNM
	var ok [4]bool
	n.ResponsavelIDs, ok[0] = idsDoCorpo(c.ResponsavelIDs, 20)
	n.ObservadorIDs, ok[1] = idsDoCorpo(c.ObservadorIDs, 50)
	n.TagIDs, ok[2] = idsDoCorpo(c.TagIDs, 50)
	n.Campos, ok[3] = valoresDoCorpo(c.Campos)
	if !ok[0] || !ok[1] || !ok[2] || !ok[3] || !uuidOpcional(c.ListaID, &n.ListaID) || !uuidOpcional(c.StatusID, &n.StatusID) ||
		!uuidOpcional(c.TarefaPaiID, &n.TarefaPaiID) || !uuidOpcional(c.TipoID, &n.TipoID) {
		return n, http.StatusBadRequest, "Dados da tarefa inválidos"
	}
	if t := numeroInvalido(c.EstimativaMin, c.Pontos); t != "" {
		return n, http.StatusUnprocessableEntity, t
	}
	n.EstimativaMin, n.Pontos = int4(c.EstimativaMin), int4(c.Pontos)
	if c.PrazoComHora != nil {
		n.PrazoComHora = pgtype.Bool{Bool: *c.PrazoComHora, Valid: true}
	}
	var t string
	if c.DescricaoRica != nil {
		if n.DescricaoRica, t = c.DescricaoRica.valida(); t != "" {
			return n, http.StatusUnprocessableEntity, t
		}
	}
	if c.Recorrencia != nil {
		if n.Recorrencia, t = c.Recorrencia.valida(); t != "" {
			return n, http.StatusUnprocessableEntity, t
		}
	}
	return n, 0, ""
}

func int4(n *int32) pgtype.Int4 {
	if n == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *n, Valid: true}
}

// conferirDatasETipo: início depois do prazo e tipo do escritório em evento que não é tarefa são 422.
func conferirDatasETipo(inicio, prazo pgtype.Timestamptz, tipo pgtype.Text, tipoID pgtype.UUID) string {
	if inicio.Valid && prazo.Valid && inicio.Time.After(prazo.Time) {
		return tituloInicioPrazo
	}
	if tipoID.Valid && tipo.Valid && tipo.String != "tarefa" {
		return tituloTipoID
	}
	return ""
}

// criarNova grava a tarefa com os campos do ClickNM na transação: o lugar (lista, status e ordem), a tarefa, as
// listas e os campos personalizados (055-C); a chave repetida devolve a já criada sem mexer em nada (cenário 6).
func criarNova(ctx context.Context, tx pgx.Tx, d Donos, quem sessao.Identidade, p db.CriarTarefaParams, c NovaClickNM) (pgtype.UUID, error) {
	l, err := lugarDaNova(ctx, tx, quem, c.TarefaPaiID, c.ListaID, c.StatusID)
	if err != nil {
		return pgtype.UUID{}, err
	}
	p.ListaID, p.StatusID, p.Ordem, p.TarefaPaiID, p.TipoID = l.ListaID, l.StatusID, l.Ordem, c.TarefaPaiID, c.TipoID
	p.DescricaoRica, p.Recorrencia, p.PrazoComHora, p.EstimativaMin, p.Pontos = c.DescricaoRica, c.Recorrencia, c.PrazoComHora, c.EstimativaMin, c.Pontos
	id, criada, err := gravar(ctx, tx, p)
	if err != nil || !criada {
		return id, err
	}
	if err := aplicarListas(ctx, tx, quem.TenantID, id, c.Listas); err != nil {
		return id, err
	}
	if c.prioridadeEscolhida && p.Prioridade == prioridadeVazia {
		m := Mudanca{Campo: "prioridade", Depois: p.Prioridade}
		if err := gravarHistorico(ctx, tx, quem.TenantID, id, quem.UsuarioID, fonteDe(ctx, quem), m); err != nil {
			return id, err
		}
	}
	cobrar := (c.ListaID.Valid || c.TarefaPaiID.Valid) && !c.semObrigatorios
	if err := gravarCamposDaNova(ctx, tx, d, quem, id, l.ListaID, c, cobrar); err != nil {
		return id, err
	}
	if !l.ListaID.Valid {
		return id, nil
	}
	return id, avisarClickNM(ctx, db.New(tx), quem.TenantID, l.EspacoID, l.ListaID)
}
