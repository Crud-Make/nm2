package comercial

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/funil"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// TipoMoverEtapa é a ação de mover o lead de etapa do funil.
const TipoMoverEtapa = "comercial.mover_etapa"

// ErrSemPermissao é o papel de quem aceitou abaixo do x-papel da rota de mover.
var ErrSemPermissao = errors.New("comercial: papel sem permissão")

// ErrDadosInvalidos é a ação aceita cujo Dados não é o que a proposta gravou.
var ErrDadosInvalidos = errors.New("comercial: dados da ação inválidos")

// mover é o Dados da ação: o lead, a etapa em que estava na proposta e a de destino.
type mover struct {
	ContatoID pgtype.UUID `json:"contatoId"`
	De        pgtype.UUID `json:"de"`
	Para      pgtype.UUID `json:"para"`
	Lead      string      `json:"lead"`
	Etapa     string      `json:"etapa"`
}

// proporMover resolve o lead e a etapa pelo nome (mais de um que casa: pede qual) e guarda a ação; nada grava.
func (v *vez) proporMover(ctx context.Context, nomeLead, nomeEtapa string) ia.Resultado {
	t, nome := v.p.Quem.TenantID, ProporMoverEtapa.Nome
	if v.acao != nil {
		return equipe.Recusar(ctx, nome, t, "Já propus uma ação nesta resposta; responda à pessoa.")
	}
	cs, err := buscar(ctx, v, nomeLead)
	if err != nil {
		return equipe.Devolver(ctx, nome, t, nil, err, "Não consegui ler o funil agora.")
	}
	var achados []funil.Cartao
	for _, c := range cs {
		achados = append(achados, c.Cartoes...)
	}
	if len(achados) != 1 {
		return equipe.Recusar(ctx, nome, t, fmt.Sprintf("Achei %d leads com esse nome; pergunte qual, com o nome completo.", len(achados)))
	}
	var destino []funil.Etapa
	for _, c := range cs {
		if casaEtapa(c.Etapa, nomeEtapa) {
			destino = append(destino, c.Etapa)
		}
	}
	if len(destino) != 1 {
		return equipe.Recusar(ctx, nome, t, "Não achei uma etapa ligada só com esse nome; pergunte qual.")
	}
	m, de := mover{Lead: achados[0].Nome, Etapa: destino[0].Rotulo}, rotuloDe(cs, achados[0].EtapaID)
	if m.ContatoID.Scan(achados[0].ContatoID) != nil || m.De.Scan(achados[0].EtapaID) != nil || m.Para.Scan(destino[0].ID) != nil {
		return equipe.Recusar(ctx, nome, t, "Não consegui ler o lead agora.")
	}
	dados, err := json.Marshal(m)
	if err != nil {
		return equipe.Devolver(ctx, nome, t, nil, err, "Não consegui montar a proposta agora.")
	}
	resumo := "Mover o lead " + m.Lead + " de " + de + " para " + m.Etapa
	v.acao = &equipe.Acao{Tipo: TipoMoverEtapa, Resumo: resumo, Dados: dados}
	return equipe.Devolver(ctx, nome, t, map[string]any{"proposta": resumo}, nil, "")
}

func rotuloDe(cs []funil.Coluna, etapaID string) string {
	for _, c := range cs {
		if c.Etapa.ID == etapaID {
			return c.Etapa.Rotulo
		}
	}
	return "a etapa atual"
}

// ExecutarAcao roda a ação aceita com a identidade de quem aceitou: confere o papel de novo e move pelo funil, que
// revalida tenant, etapa ligada e a etapa de origem (409 se o lead já mudou).
func (a *Agente) ExecutarAcao(ctx context.Context, quem sessao.Identidade, ac equipe.Acao) (string, error) {
	if ac.Tipo != TipoMoverEtapa {
		return "", fmt.Errorf("comercial: tipo de ação desconhecido %q", ac.Tipo)
	}
	if !quem.Papel.Alcanca(papelMinimo) {
		return "", ErrSemPermissao
	}
	var m mover
	if json.Unmarshal(ac.Dados, &m) != nil || !m.ContatoID.Valid || !m.De.Valid || !m.Para.Valid {
		return "", ErrDadosInvalidos
	}
	if _, err := funil.Mover(ctx, a.pool, quem, m.ContatoID, m.De, m.Para); err != nil {
		return "", fmt.Errorf("mover etapa: %w", err)
	}
	return "Pronto: " + m.Lead + " foi para " + m.Etapa + ".", nil
}
