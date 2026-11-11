package agente

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/agente/internal/db"
)

// Versao é uma versão das instruções de um papel (contrato, schema VersaoAgente).
type Versao struct {
	Numero       int32
	Status       string
	Instrucoes   string
	Palavras     []string // só as do escritório
	CriadaEm     time.Time
	PublicadaEm  time.Time // zero no rascunho
	CriadaPor    string    // nome; "" na versão que o sistema criou
	PublicadaPor string
	VetosPorTipo []Contagem // dos atendimentos desta versão, o mais comum primeiro (spec 052, cenário 3)
	criadaPorID  pgtype.UUID
	publicouID   pgtype.UUID
}

// Motivos que impedem publicar (cenário 29), na ordem em que a tela mostra o primeiro.
const (
	MotivoSemRascunho = "Não há rascunho para publicar"
	MotivoIgual       = "O rascunho é igual à versão publicada"
	MotivoSemCanal    = "Conecte um canal antes de publicar"
)

// ErroBloqueio é publicar ou reverter com um motivo do cenário 29: vira 409 com o motivo.
type ErroBloqueio struct{ Motivo string }

func (e *ErroBloqueio) Error() string { return "bloqueado: " + e.Motivo }

// Listar devolve os papéis do sistema e os criados, os arquivados por último, com a publicada, o rascunho e o bloqueio de publicar; cria os papéis que faltam.
func (m *Modulo) Listar(ctx context.Context, tenant pgtype.UUID) ([]Agente, error) {
	canal, err := m.canalConectado(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("canal conectado: %w", err)
	}
	var as []Agente
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		if err := GarantirPapeis(ctx, tx, tenant, m.nicho); err != nil {
			return err
		}
		as, err = m.lerAtuais(ctx, db.New(tx), tenant, canal)
		return err
	})
	if err != nil {
		return nil, err
	}
	ps := make([]*Agente, len(as))
	for i := range as {
		ps[i] = &as[i]
	}
	alvo := map[versaoDoAgente]*Versao{}
	for _, a := range ps {
		alvo[versaoDoAgente{a.ID, a.Publicada.Numero}] = &a.Publicada
	}
	if err := m.preencherVetos(ctx, tenant, pgtype.UUID{}, alvo); err != nil {
		return nil, err
	}
	return as, m.preencherNomes(ctx, tenant, versoesDe(ps...))
}

// versoesDe aponta a publicada e o rascunho de cada papel, para preencherNomes.
func versoesDe(as ...*Agente) []*Versao {
	vs := make([]*Versao, 0, 2*len(as))
	for _, a := range as {
		vs = append(vs, &a.Publicada)
		if a.Rascunho != nil {
			vs = append(vs, a.Rascunho)
		}
	}
	return vs
}

// Ler devolve um agente como Listar o monta.
func (m *Modulo) Ler(ctx context.Context, tenant, id pgtype.UUID) (Agente, error) {
	as, err := m.Listar(ctx, tenant)
	if err != nil {
		return Agente{}, err
	}
	return doID(as, id)
}

// lerPapel é um agente como lerAtuais o monta, na transação de quem chama.
func (m *Modulo) lerPapel(ctx context.Context, q *db.Queries, tenant, id pgtype.UUID, canal bool) (Agente, error) {
	as, err := m.lerAtuais(ctx, q, tenant, canal)
	if err != nil {
		return Agente{}, err
	}
	return doID(as, id)
}

func doID(as []Agente, id pgtype.UUID) (Agente, error) {
	for _, a := range as {
		if a.ID == id {
			return a, nil
		}
	}
	return Agente{}, fmt.Errorf("agente %s sumiu na mesma leitura", id.String())
}

// lerAtuais monta os papéis com o bloqueio de publicar; na transação de publicar, depois da trava, é a conferência do servidor.
func (m *Modulo) lerAtuais(ctx context.Context, q *db.Queries, tenant pgtype.UUID, canal bool) ([]Agente, error) {
	papeis, err := q.ListarPapeis(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("listar agentes: %w", err)
	}
	linhas, err := q.LerVersoesAtuais(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("ler versões atuais: %w", err)
	}
	as := make([]Agente, 0, len(papeis))
	for _, p := range papeis {
		a := m.agenteDaLinha(p)
		for _, l := range linhas {
			if l.AgenteID != p.ID {
				continue
			}
			v := m.versao(db.ListarVersoesRow{Numero: l.Numero, Status: l.Status, Instrucoes: l.Instrucoes,
				PalavrasPassagem: l.PalavrasPassagem, CriadaPor: l.CriadaPor, CriadaEm: l.CriadaEm,
				PublicadaPor: l.PublicadaPor, PublicadaEm: l.PublicadaEm})
			if v.Status == StatusRascunho {
				a.Rascunho = &v
			} else {
				a.Publicada = v
			}
		}
		a.BloqueioPublicar = bloqueio(a, canal)
		as = append(as, a)
	}
	return as, nil
}

// agenteDaLinha monta o agente sem as versões; cadastro e números só no criado.
func (m *Modulo) agenteDaLinha(p db.ListarPapeisRow) Agente {
	a := Agente{ID: p.ID, Papel: p.Papel, Ligado: p.Ligado, ModoAssistido: p.ModoAssistido, PalavrasDoNicho: m.palavrasDoNicho(p.Papel),
		ArquivadoEm: p.ArquivadoEm.Time}
	if p.Papel == PapelCriado {
		a.Cadastro = Cadastro{Nome: p.Nome.String, Assunto: p.Assunto.String, Exemplos: p.Exemplos}
		a.Numeros = Numeros{Todos: p.TodosOsNumeros, Numeros: p.Numeros, Instagram: p.AtendeInstagram}
	}
	return a
}

// bloqueio devolve o primeiro motivo que impede publicar, ou "" (cenário 29).
func bloqueio(a Agente, canal bool) string {
	switch {
	case a.Rascunho == nil:
		return MotivoSemRascunho
	case strings.TrimSpace(a.Rascunho.Instrucoes) == strings.TrimSpace(a.Publicada.Instrucoes) && mesmoConjunto(a.Rascunho.Palavras, a.Publicada.Palavras):
		return MotivoIgual
	case !canal:
		return MotivoSemCanal
	}
	return ""
}

func (m *Modulo) versao(l db.ListarVersoesRow) Versao {
	return Versao{
		Numero: l.Numero, Status: l.Status, Instrucoes: l.Instrucoes, Palavras: m.doEscritorio(l.PalavrasPassagem),
		CriadaEm: l.CriadaEm.Time, PublicadaEm: l.PublicadaEm.Time, criadaPorID: l.CriadaPor, publicouID: l.PublicadaPor,
	}
}

// preencherNomes resolve quem criou e quem publicou numa chamada só ao módulo usuario.
func (m *Modulo) preencherNomes(ctx context.Context, tenant pgtype.UUID, vs []*Versao) error {
	var ids []pgtype.UUID
	for _, v := range vs {
		for _, id := range []pgtype.UUID{v.criadaPorID, v.publicouID} {
			if id.Valid {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return nil
	}
	nomes, err := m.nomes(ctx, tenant, ids)
	if err != nil {
		return fmt.Errorf("nomes das versões: %w", err)
	}
	for _, v := range vs {
		v.CriadaPor, v.PublicadaPor = nomes[v.criadaPorID], nomes[v.publicouID]
	}
	return nil
}
