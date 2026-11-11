package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
)

// Resultados da escolha (coluna escolhas_de_agente.resultado).
const (
	escolhaGrudou = "escolheu"
	escolhaAbaixo = "abaixo" // guarda o candidato
	escolhaNenhum = "nenhum"
	escolhaFalhou = "falhou"
)

// decisao é quem responde o turno: o papel lido, o agente criado (zero = Atendimento geral) e a escolha a registrar.
type decisao struct {
	papel     db.LerPapelParaTurnoRow
	agente    pgtype.UUID
	escolha   *Escolha
	resultado string // vazio: o classificador não rodou (agente já grudado, sem criados ligados ou no teto)
	uso       ia.Uso
}

// rotear decide o agente do turno (spec 029, cenários 9 a 14); falha do classificador não derruba o turno.
func (t *Turno) rotear(ctx context.Context, tenant, conv pgtype.UUID, c conversa.Contexto, geral db.LerPapelParaTurnoRow) (decisao, error) {
	r := decisao{papel: geral}
	if c.AgenteID.Valid {
		p, ok, err := t.lerCriado(ctx, tenant, c.AgenteID)
		if err != nil || ok {
			return decisao{papel: p, agente: c.AgenteID}, err
		}
		// Arquivado ou desligado: solta, e a conversa volta à escolha como se não tivesse agente (cenário 6).
		if err := conversa.SoltarAgente(ctx, t.Pool, tenant, conv); err != nil {
			return r, err
		}
	}
	if t.consumo.bloqueado(ctx, tenant) {
		return r, nil // no teto, o turno passa sem modelo e não gasta com a escolha
	}
	elegiveis, err := t.elegiveis(ctx, tenant, pgtype.Text{String: c.Canal, Valid: true}, c.CanalWhatsappID)
	if err != nil || len(elegiveis) == 0 {
		return r, err // cenário 9: sem criado ligado, nada muda e o classificador não é chamado
	}
	doCliente, _ := rajada(c.Mensagens)
	esc, uso, err := classificarAgente(ctx, t.Modelo, doCliente, elegiveis)
	r.uso, r.escolha = uso, &esc
	switch {
	case ctx.Err() != nil:
		return r, fmt.Errorf("roteador: %w", ctx.Err())
	case err != nil:
		slog.WarnContext(ctx, "agente: roteador falhou; o Atendimento geral responde", "erro", err)
		r.resultado, r.escolha = escolhaFalhou, nil
		return r, nil
	case esc.Agente == nil:
		r.resultado = escolhaNenhum
		return r, nil
	case !esc.gruda():
		r.resultado = escolhaAbaixo
		return r, nil
	}
	return t.grudar(ctx, tenant, conv, r)
}

// grudar põe o escolhido na conversa e lê a versão dele; se outro turno grudou antes, este responde pelo geral.
func (t *Turno) grudar(ctx context.Context, tenant, conv pgtype.UUID, r decisao) (decisao, error) {
	p, ok, err := t.lerCriado(ctx, tenant, r.escolha.Agente.ID)
	if err != nil || !ok {
		r.resultado = escolhaNenhum
		return r, err
	}
	grudou, err := conversa.GrudarAgente(ctx, t.Pool, tenant, conv, r.escolha.Agente.ID)
	if err != nil || !grudou {
		r.resultado = escolhaNenhum
		return r, err
	}
	slog.InfoContext(ctx, conversa.AvisoAgenteEscolhido, "tenant_id", tenant.String(), "conversa_id", conv.String(),
		"agente_id", r.escolha.Agente.ID.String(), "confianca", r.escolha.Confianca)
	r.papel, r.agente, r.resultado = p, r.escolha.Agente.ID, escolhaGrudou
	return r, nil
}

// lerCriado lê a versão publicada do agente criado; falso quando foi arquivado ou desligado.
func (t *Turno) lerCriado(ctx context.Context, tenant, agente pgtype.UUID) (db.LerPapelParaTurnoRow, bool, error) {
	l, err := db.New(t.Pool).LerCriadoParaTurno(ctx, db.LerCriadoParaTurnoParams{TenantID: tenant, ID: agente})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.LerPapelParaTurnoRow{}, false, nil
	}
	if err != nil {
		return db.LerPapelParaTurnoRow{}, false, fmt.Errorf("ler agente criado do turno: %w", err)
	}
	p := db.LerPapelParaTurnoRow{Ligado: l.Ligado, ModoAssistido: l.ModoAssistido, VersaoID: l.VersaoID,
		Versao: l.Versao, Instrucoes: l.Instrucoes, PalavrasPassagem: l.PalavrasPassagem}
	return p, l.Ligado && !l.Arquivado, nil
}

// elegiveis são os criados ligados que atendem o canal e o número da conversa; canal nulo, todos (o Testar).
func (t *Turno) elegiveis(ctx context.Context, tenant pgtype.UUID, canal pgtype.Text, numero pgtype.UUID) ([]Elegivel, error) {
	ls, err := db.New(t.Pool).AgentesElegiveis(ctx, db.AgentesElegiveisParams{TenantID: tenant, Canal: canal, CanalWhatsappID: numero})
	if err != nil {
		return nil, fmt.Errorf("ler agentes elegíveis: %w", err)
	}
	es := make([]Elegivel, 0, len(ls))
	for _, l := range ls {
		es = append(es, Elegivel{ID: l.ID, Nome: l.Nome, Assunto: l.Assunto, Exemplos: l.Exemplos})
	}
	return es, nil
}

// registrarEscolha grava a escolha do turno sem o texto do cliente (cenário 14); falha só vai ao log.
func (t *Turno) registrarEscolha(ctx context.Context, e *execucao, r decisao) {
	if r.resultado == "" {
		return
	}
	p := db.GravarEscolhaDeAgenteParams{TenantID: e.tenant, ConversaID: e.conv, TurnoID: e.turno, Resultado: r.resultado}
	if r.escolha != nil {
		p.Confianca = pgtype.Float4{Float32: float32(r.escolha.Confianca), Valid: true}
		if r.escolha.Agente != nil && (r.resultado == escolhaGrudou || r.resultado == escolhaAbaixo) {
			p.AgenteID = r.escolha.Agente.ID
		}
	}
	if _, err := db.New(t.Pool).GravarEscolhaDeAgente(ctx, p); err != nil {
		slog.WarnContext(ctx, "agente: gravar escolha do roteador", "erro", err)
	}
}

// papelDoDisparo é quem fala no turno que não nasce de mensagem do cliente (retorno da 028, resposta da equipe da 021):
// o agente criado da conversa, se ainda ligado; senão o Atendimento geral. Sem classificar: não há mensagem nova.
func (t *Turno) papelDoDisparo(ctx context.Context, tenant pgtype.UUID, c conversa.Contexto, geral db.LerPapelParaTurnoRow) (db.LerPapelParaTurnoRow, pgtype.UUID, error) {
	if !c.AgenteID.Valid {
		return geral, pgtype.UUID{}, nil
	}
	p, ok, err := t.lerCriado(ctx, tenant, c.AgenteID)
	if err != nil || !ok {
		return geral, pgtype.UUID{}, err
	}
	return p, c.AgenteID, nil
}
