package orquestrador

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Memorias cuida do que o Caco lembra (spec 078): a tela, o job que lê cada resposta e o resumo da ligação por voz.
type Memorias struct {
	pool    *pgxpool.Pool
	modelo  ia.Modelo
	teto    Teto
	pessoas Pessoas
}

// NovasMemorias recebe do main o pool, o modelo da plataforma, o teto e as portas do usuario.
func NovasMemorias(pool *pgxpool.Pool, modelo ia.Modelo, teto Teto, pessoas Pessoas) *Memorias {
	return &Memorias{pool: pool, modelo: modelo, teto: teto, pessoas: pessoas}
}

// CacoMemoria é o schema CacoMemoria do contrato.
type CacoMemoria struct {
	ID           string    `json:"id"`
	UsuarioID    string    `json:"usuarioId,omitempty"`
	UsuarioNome  string    `json:"usuarioNome,omitempty"`
	Tipo         string    `json:"tipo"`
	Texto        string    `json:"texto"`
	ClienteID    string    `json:"clienteId,omitempty"`
	ClienteNome  string    `json:"clienteNome,omitempty"`
	PodeEditar   bool      `json:"podeEditar"`
	CriadaEm     time.Time `json:"criadaEm"`
	AtualizadaEm time.Time `json:"atualizadaEm"`
}

func cacoMemoriaDe(quem sessao.Identidade, m db.CacoMemoria, nome, cliente string) CacoMemoria {
	out := CacoMemoria{PodeEditar: podeMudar(quem, doEscritorio(m)), ID: m.ID.String(), UsuarioNome: nome, ClienteNome: cliente, Tipo: m.Tipo, Texto: semSegredo(m.Texto), CriadaEm: m.CriadaEm.Time,
		AtualizadaEm: m.AtualizadaEm.Time}
	if m.UsuarioID.Valid {
		out.UsuarioID = m.UsuarioID.String()
	}
	if m.ClienteID.Valid {
		out.ClienteID = m.ClienteID.String()
	}
	return out
}

func doEscritorio(m db.CacoMemoria) bool { return !m.UsuarioID.Valid && !m.ClienteID.Valid }

// blocoDoContexto é o que o Caco lembra para esta pergunta, pronto para o prompt; falha de leitura não derruba a resposta.
func blocoDoContexto(ctx context.Context, b db.DBTX, p db.PedidosAgenteInterno, quem sessao.Identidade, conversa []ia.Mensagem) string {
	ms, err := memoriasDoContexto(ctx, b, quem, p.ClienteID, ultimaFala(conversa), memoriasNoContexto)
	if err != nil {
		logFalha(ctx, p, "memorias", err)
		return ""
	}
	return blocoDeMemorias(ms)
}

// aplicarMemoria grava uma operação do modelo já conferida: lembrar cria, atualizar cria a que substitui a antiga, esquecer
// marca esquecida.
func (n *Memorias) aplicarMemoria(ctx context.Context, tenant, usuario, origem pgtype.UUID, o operacaoDeMemoria) error {
	return aplicarCom(ctx, db.New(n.pool), tenant, usuario, origem, o)
}

func aplicarCom(ctx context.Context, q *db.Queries, tenant, usuario, origem pgtype.UUID, o operacaoDeMemoria) error {
	var id pgtype.UUID
	if o.Acao != "lembrar" && id.Scan(o.ID) != nil {
		return nil
	}
	var err error
	switch o.Acao {
	case "lembrar":
		dono := usuario
		if o.Escritorio || o.clienteID.Valid {
			dono = pgtype.UUID{}
		}
		_, err = q.InserirCacoMemoria(ctx, db.InserirCacoMemoriaParams{TenantID: tenant, UsuarioID: dono, Tipo: o.Tipo,
			Texto: o.Texto, ClienteID: o.clienteID, OrigemMensagemID: origem})
	case "atualizar":
		_, err = q.SubstituirCacoMemoria(ctx, db.SubstituirCacoMemoriaParams{TenantID: tenant, ID: id, UsuarioID: usuario,
			ClienteID: o.clienteID, Tipo: o.Tipo, Texto: o.Texto, OrigemMensagemID: origem})
	case acaoRepetir:
		_, err = q.AtualizarCacoMemoria(ctx, db.AtualizarCacoMemoriaParams{TenantID: tenant, ID: id, UsuarioID: usuario,
			ClienteID: o.clienteID, Tipo: o.Tipo, Texto: o.Texto})
	case "esquecer":
		_, err = q.EsquecerCacoMemoria(ctx, db.EsquecerCacoMemoriaParams{TenantID: tenant, ID: id, UsuarioID: usuario, ClienteID: o.clienteID})
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s memória do Caco: %w", o.Acao, err)
	}
	return nil
}

// ListarMemorias é a tela "O que o Caco lembra": as da pessoa, as do escritório ou todas, com as dos clientes.
func (n *Memorias) ListarMemorias(ctx context.Context, quem sessao.Identidade, escopo string) ([]CacoMemoria, error) {
	q := db.New(n.pool)
	ms, err := soVisiveis(ctx, n.pool, quem, memoriasNaTela, func(pagina, pular int32) ([]db.ListarCacoMemoriasTelaRow, error) {
		return q.ListarCacoMemoriasTela(ctx, db.ListarCacoMemoriasTelaParams{TenantID: quem.TenantID,
			UsuarioID: quem.UsuarioID, Direcao: quem.Papel.Alcanca(sessao.Admin), Escopo: escopo, Limite: pagina, Pular: pular})
	}, func(m db.ListarCacoMemoriasTelaRow) string { return m.CacoMemoria.Texto })
	if err != nil {
		return nil, fmt.Errorf("listar memórias do Caco: %w", err)
	}
	out := make([]CacoMemoria, 0, len(ms))
	for _, m := range ms {
		out = append(out, cacoMemoriaDe(quem, m.CacoMemoria, m.UsuarioNome, m.ClienteNome))
	}
	return out, nil
}

// verMemoria lê a própria, a do escritório ou a de cliente, mesmo esquecida; a que cita tarefa privada que a pessoa não vê e a do
// cliente travado, para quem não é da direção, são ErrNaoEncontrada, igual à alheia.
func (n *Memorias) verMemoria(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) (db.CacoMemoria, error) {
	m, err := db.New(n.pool).VerCacoMemoria(ctx, db.VerCacoMemoriaParams{TenantID: quem.TenantID, ID: id, UsuarioID: quem.UsuarioID,
		Direcao: quem.Papel.Alcanca(sessao.Admin)})
	if errors.Is(err, pgx.ErrNoRows) {
		return m, ErrNaoEncontrada
	}
	if err != nil {
		return m, fmt.Errorf("ver memória do Caco: %w", err)
	}
	ocultos, err := tarefa.TitulosOcultosDe(ctx, n.pool, quem)
	if err != nil {
		return m, fmt.Errorf("ver memória do Caco: %w", err)
	}
	if ocultos.Citado(m.Texto) {
		return m, ErrNaoEncontrada
	}
	return m, nil
}

// memoriaParaMudar é a verMemoria que quem pede pode editar ou apagar: a do escritório, só a direção (errSoADirecao).
func (n *Memorias) memoriaParaMudar(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) (db.CacoMemoria, error) {
	m, err := n.verMemoria(ctx, quem, id)
	if err == nil && !podeMudar(quem, doEscritorio(m)) {
		err = errSoADirecao
	}
	return m, err
}

// EditarMemoria corrige texto e tipo; vazio mantém o que era. De outra pessoa ou esquecida é ErrNaoEncontrada; texto novo
// que cita tarefa privada não entra na do escritório nem na do cliente (errMemoriaPrivada).
func (n *Memorias) EditarMemoria(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, texto, tipo string) (CacoMemoria, error) {
	atual, err := n.memoriaParaMudar(ctx, quem, id)
	if err != nil {
		return CacoMemoria{}, err
	}
	texto, tipo = semSegredo(cmp.Or(texto, atual.Texto)), cmp.Or(tipo, atual.Tipo) // PATCH parcial: completa com o que era
	if !atual.UsuarioID.Valid && texto != atual.Texto {
		privada, err := citaPrivada(ctx, n.pool, quem.TenantID, texto)
		if err != nil {
			return CacoMemoria{}, err
		}
		if privada {
			return CacoMemoria{}, errMemoriaPrivada
		}
	}
	m, err := db.New(n.pool).AtualizarCacoMemoria(ctx, db.AtualizarCacoMemoriaParams{TenantID: quem.TenantID, ID: id,
		UsuarioID: quem.UsuarioID, ClienteID: atual.ClienteID, Tipo: tipo, Texto: texto})
	if errors.Is(err, pgx.ErrNoRows) {
		return CacoMemoria{}, ErrNaoEncontrada
	}
	if err != nil {
		return CacoMemoria{}, fmt.Errorf("editar memória do Caco: %w", err)
	}
	return cacoMemoriaDe(quem, m, "", ""), nil
}

// EsquecerMemoria marca a memória esquecida; repetir não é erro (204), a que a pessoa não vê é ErrNaoEncontrada.
func (n *Memorias) EsquecerMemoria(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) error {
	m, err := n.memoriaParaMudar(ctx, quem, id)
	if err != nil {
		return err
	}
	if _, err := db.New(n.pool).EsquecerCacoMemoria(ctx, db.EsquecerCacoMemoriaParams{TenantID: quem.TenantID, ID: id,
		UsuarioID: quem.UsuarioID, ClienteID: m.ClienteID}); err != nil {
		return fmt.Errorf("esquecer memória do Caco: %w", err)
	}
	return nil
}
