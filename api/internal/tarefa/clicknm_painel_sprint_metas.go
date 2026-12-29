package tarefa

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Cards sprint e metas do painel (spec 055-I2): leem o que a 055-J (VerSprintsDaPasta) e a 055-H (VeMetasPrivadas e
// MontarMetas) já calculam, sem query nova.

var modosSprint = conjunto("burndown", "velocidade")

// Limites do contrato: DadosCardSprint.sprints maxItems 100; CardMetas.metaIds de 1 a 10.
const (
	maxSprintsNoCard = 100
	maxMetasNoCard   = 10
)

// sprintDoCard confere o modo e que pastaId é uma pasta de sprints que a pessoa vê (senão 422 no pastaId).
func (c *conferencia) sprintDoCard(caminho string, k *CardPainel) error {
	if err := exigir(modosSprint[k.Modo], caminho+".modo"); err != nil {
		return err
	}
	var id pgtype.UUID
	if id.Scan(k.PastaID) != nil {
		return erroCard(caminho + ".pastaId")
	}
	if _, err := pastaDeSprints(c.ctx, c.q, c.quem, id); err != nil {
		if errors.Is(err, ErrNoNaoEncontrado) {
			return ErroConfig(caminho+".pastaId", "Pasta de sprints não encontrada")
		}
		return err
	}
	k.PastaID = id.String()
	return nil
}

// metasDoCard confere de 1 a 10 ids únicos; se a meta existe e é visível fica para a leitura (nunca 422 por isso).
func metasDoCard(caminho string, k *CardPainel) error {
	if len(k.MetaIDs) < 1 || len(k.MetaIDs) > maxMetasNoCard {
		return erroCard(caminho + ".metaIds")
	}
	ids, ok := uuidsUnicos(k.MetaIDs, maxMetasNoCard)
	if !ok {
		return erroCard(caminho + ".metaIds")
	}
	k.MetaIDs = textos(ids)
	return nil
}

// sprintsDoCard devolve a velocidade e, no burndown, as últimas 100 sprints da pasta.
func sprintsDoCard(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, card CardPainel) (DadosCard, error) {
	var pasta pgtype.UUID
	if pasta.Scan(card.PastaID) != nil {
		return DadosCard{}, erroCard("card.pastaId")
	}
	s, err := VerSprintsDaPasta(ctx, tx, quem, pasta)
	if err != nil {
		return DadosCard{}, err
	}
	d := DadosCard{Tipo: dadoSprint, Sprints: []PontoSprintCard{}, Velocidade: s.Velocidade}
	if card.Modo != "burndown" {
		return d, nil
	}
	for _, p := range s.Sprints[max(0, len(s.Sprints)-maxSprintsNoCard):] {
		d.Sprints = append(d.Sprints, PontoSprintCard{Numero: p.Numero, Nome: p.Nome, Estado: p.Estado, Total: p.Total,
			Concluido: p.Concluido, Previsao: p.Previsao})
	}
	return d, nil
}

// metasDoPainel lê as metas pedidas numa consulta só (sem query dentro de for); a que a pessoa não vê sai da
// lista sem erro, e a ordem devolvida é a do card.
func metasDoPainel(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, card CardPainel) (DadosCard, error) {
	ids := make([]pgtype.UUID, 0, len(card.MetaIDs))
	for _, s := range card.MetaIDs {
		var id pgtype.UUID
		if id.Scan(s) != nil {
			return DadosCard{}, erroCard("card.metaIds")
		}
		ids = append(ids, id)
	}
	linhas, err := db.New(tx).MetasPorIds(ctx, db.MetasPorIdsParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID,
		VeMetasPrivadas: VeMetasPrivadas(quem), Ids: ids})
	if err != nil {
		return DadosCard{}, fmt.Errorf("metas do card: %w", err)
	}
	vistas := make(map[pgtype.UUID]db.Meta, len(linhas))
	for _, l := range linhas {
		vistas[l.Meta.ID] = l.Meta
	}
	ms := make([]db.Meta, 0, len(ids))
	for _, id := range ids {
		if m, ok := vistas[id]; ok {
			ms = append(ms, m)
		}
	}
	metas, err := MontarMetas(ctx, tx, Donos{Nomes: semNomes}, quem, ms, false)
	if err != nil {
		return DadosCard{}, err
	}
	d := DadosCard{Tipo: dadoMetas, Metas: make([]MetaNoCard, 0, len(metas))}
	for _, m := range metas {
		d.Metas = append(d.Metas, MetaNoCard{ID: m.ID, Numero: m.Numero, Nome: m.Nome, Cor: m.Cor, Progresso: m.Progresso,
			Prazo: m.Prazo})
	}
	return d, nil
}

// semNomes: o card de metas não mostra quem criou, então não pergunta os nomes ao módulo usuario.
func semNomes(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) {
	return map[pgtype.UUID]string{}, nil
}
