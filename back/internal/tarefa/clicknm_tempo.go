package tarefa

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// EventoTempoLancado sai a cada lançamento fechado, manual ou do cronômetro (spec 055-G), só com os ids.
var EventoTempoLancado = eventos.Declarar("tempo.lancado.v1")

// Erros do controle de tempo; o falharTempo dá o status de cada um.
var (
	ErrTempoNaoEncontrado = errors.New("lançamento de tempo não encontrado")
	ErrSemCronometro      = errors.New("nenhum cronômetro ativo")
	ErrCronometroAtivo    = errors.New("cronômetro ativo não se edita nem se apaga")
	ErrSoDonoDoTempo      = errors.New("só o dono, o gestor ou o admin mexe no lançamento")
	ErrSoGestorTempo      = errors.New("lançar ou ver o tempo de outra pessoa é do gestor ou do admin")
	ErrPessoaDaFolha      = errors.New("pessoa da folha não é da equipe")
)

// campoHistoricoTempo é o campo do histórico de cada lançamento (spec 055-G).
const campoHistoricoTempo = "tempo"

// LancamentoTempo é o schema LancamentoTempo; sem Fim nem DuracaoSeg é o cronômetro ativo.
type LancamentoTempo struct {
	ID         string       `json:"id"`
	TarefaID   string       `json:"tarefaId"`
	Usuario    Responsavel  `json:"usuario"`
	Inicio     time.Time    `json:"inicio"`
	Fim        *time.Time   `json:"fim,omitempty"`
	DuracaoSeg *int32       `json:"duracaoSeg,omitempty"`
	Faturavel  bool         `json:"faturavel"`
	Notas      string       `json:"notas,omitempty"`
	Tags       []string     `json:"tags"`
	Origem     string       `json:"origem"`
	CriadoPor  *Responsavel `json:"criadoPor,omitempty"`
	CriadoEm   time.Time    `json:"criadoEm"`
}

// refTempo é o que o histórico guarda do lançamento: o id, de quem é e quanto durou.
type refTempo struct {
	ID         string `json:"id"`
	UsuarioID  string `json:"usuarioId"`
	DuracaoSeg int32  `json:"duracaoSeg"`
}

// lancamentoDe monta o schema da linha com os nomes já resolvidos.
func lancamentoDe(l db.TempoLancamento, nomes map[pgtype.UUID]string) LancamentoTempo {
	t := LancamentoTempo{
		ID: l.ID.String(), TarefaID: l.TarefaID.String(), Usuario: Responsavel{ID: l.UsuarioID.String(), Nome: nomes[l.UsuarioID]},
		Inicio: l.Inicio.Time, Fim: instante(l.Fim), DuracaoSeg: minutos(l.DuracaoSeg), Faturavel: l.Faturavel,
		Notas: l.Notas.String, Tags: l.Tags, Origem: l.Origem, CriadoEm: l.CriadoEm.Time,
	}
	if t.Tags == nil {
		t.Tags = []string{}
	}
	if l.CriadoPor.Valid {
		t.CriadoPor = &Responsavel{ID: l.CriadoPor.String(), Nome: nomes[l.CriadoPor]}
	}
	return t
}

// montarLancamento resolve os nomes da pessoa e de quem lançou e monta o schema.
func montarLancamento(ctx context.Context, d Donos, tenant pgtype.UUID, l db.TempoLancamento) (LancamentoTempo, error) {
	nomes, err := d.Nomes(ctx, tenant, validos([]pgtype.UUID{l.UsuarioID, l.CriadoPor}))
	if err != nil {
		return LancamentoTempo{}, fmt.Errorf("nomes do lançamento: %w", err)
	}
	return lancamentoDe(l, nomes), nil
}

// tempoVisivel lê o lançamento e confere que a pessoa vê a tarefa dele (espaço privado = 404) e pode mexer nele.
func tempoVisivel(ctx context.Context, b Banco, quem sessao.Identidade, id pgtype.UUID) (db.TempoLancamento, error) {
	l, err := db.New(b).BuscarTempo(ctx, db.BuscarTempoParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return l, ErrTempoNaoEncontrado
	}
	if err != nil {
		return l, fmt.Errorf("buscar lançamento: %w", err)
	}
	if _, err := tarefaVisivel(ctx, b, quem, l.TarefaID); err != nil {
		if errors.Is(err, ErrNaoEncontrada) {
			return l, ErrTempoNaoEncontrado
		}
		return l, err
	}
	if l.UsuarioID != quem.UsuarioID && !quem.Papel.Alcanca(sessao.Gestor) {
		return l, ErrSoDonoDoTempo
	}
	if !l.Fim.Valid {
		return l, ErrCronometroAtivo
	}
	return l, nil
}

// registrarTempo grava a linha campo=tempo no histórico da tarefa; com novo (lançamento fechado), publica
// tempo.lancado.v1. antes ou depois nulos são o lançamento que nasceu ou saiu.
func registrarTempo(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tarefa pgtype.UUID, antes, depois *db.TempoLancamento, novo bool) error {
	m := Mudanca{Campo: campoHistoricoTempo, Antes: refDoTempo(antes), Depois: refDoTempo(depois)}
	if err := gravarHistorico(ctx, tx, quem.TenantID, tarefa, quem.UsuarioID, fonteDe(ctx, quem), m); err != nil {
		return err
	}
	if !novo || depois == nil {
		return nil
	}
	id := depois.ID.String()
	ev := eventos.Evento{Nome: EventoTempoLancado, Chave: id, Dados: eventos.Dados{"tarefaId": tarefa.String(), "lancamentoId": id}}
	if err := eventos.Publicar(ctx, tx, quem.TenantID, ev); err != nil {
		return fmt.Errorf("publicar tempo lançado: %w", err)
	}
	return nil
}

func refDoTempo(l *db.TempoLancamento) *refTempo {
	if l == nil {
		return nil
	}
	return &refTempo{ID: l.ID.String(), UsuarioID: l.UsuarioID.String(), DuracaoSeg: l.DuracaoSeg.Int32}
}
