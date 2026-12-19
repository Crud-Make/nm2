package orquestrador

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// CacoMemoria é o schema CacoMemoria do contrato.
type CacoMemoria struct {
	ID           string    `json:"id"`
	UsuarioID    string    `json:"usuarioId,omitempty"`
	UsuarioNome  string    `json:"usuarioNome,omitempty"`
	Tipo         string    `json:"tipo"`
	Texto        string    `json:"texto"`
	ClienteID    string    `json:"clienteId,omitempty"`
	CriadaEm     time.Time `json:"criadaEm"`
	AtualizadaEm time.Time `json:"atualizadaEm"`
}

func cacoMemoriaDe(m db.CacoMemoria, nome string) CacoMemoria {
	out := CacoMemoria{ID: m.ID.String(), UsuarioNome: nome, Tipo: m.Tipo, Texto: m.Texto, CriadaEm: m.CriadaEm.Time,
		AtualizadaEm: m.AtualizadaEm.Time}
	if m.UsuarioID.Valid {
		out.UsuarioID = m.UsuarioID.String()
	}
	if m.ClienteID.Valid {
		out.ClienteID = m.ClienteID.String()
	}
	return out
}

// memoriasDe lê as memórias da pessoa e do escritório que entram no contexto do Caco, mais novas primeiro.
// As do cliente citado (pasta aberta na tela) vêm primeiro.
func (n *Interno) memoriasDe(ctx context.Context, tenant, usuario, cliente pgtype.UUID, limite int) ([]memoriaLida, error) {
	ms, err := db.New(n.pool).ListarCacoMemoriasContexto(ctx, db.ListarCacoMemoriasContextoParams{TenantID: tenant,
		UsuarioID: usuario, ClienteID: cliente, Limite: int32(limite)})
	if err != nil {
		return nil, fmt.Errorf("memórias do Caco: %w", err)
	}
	out := make([]memoriaLida, 0, len(ms))
	for _, m := range ms {
		out = append(out, memoriaLida{ID: m.ID.String(), Tipo: m.Tipo, Texto: m.Texto, DoEscritorio: !m.UsuarioID.Valid})
	}
	return out, nil
}

// blocoDoContexto é o que o Caco lembra, pronto para o prompt; falha de leitura não derruba a resposta.
func (n *Interno) blocoDoContexto(ctx context.Context, p db.PedidosAgenteInterno, cliente pgtype.UUID) string {
	ms, err := n.memoriasDe(ctx, p.TenantID, p.UsuarioID, cliente, memoriasNoContexto)
	if err != nil {
		logFalha(ctx, p, "memorias", err)
		return ""
	}
	return blocoDeMemorias(ms)
}

// aplicarMemoria grava uma operação do modelo: lembrar cria, atualizar troca o texto, esquecer marca esquecida.
func (n *Interno) aplicarMemoria(ctx context.Context, tenant, usuario, origem pgtype.UUID, o operacaoDeMemoria) error {
	q := db.New(n.pool)
	var id pgtype.UUID
	if o.Acao != "lembrar" && id.Scan(o.ID) != nil {
		return nil
	}
	var err error
	switch o.Acao {
	case "lembrar":
		dono := usuario
		if o.Escritorio {
			dono = pgtype.UUID{}
		}
		_, err = q.InserirCacoMemoria(ctx, db.InserirCacoMemoriaParams{TenantID: tenant, UsuarioID: dono, Tipo: o.Tipo,
			Texto: o.Texto, OrigemMensagemID: origem})
	case "atualizar":
		_, err = q.AtualizarCacoMemoria(ctx, db.AtualizarCacoMemoriaParams{TenantID: tenant, ID: id, UsuarioID: usuario,
			Tipo: o.Tipo, Texto: o.Texto})
	case "esquecer":
		_, err = q.EsquecerCacoMemoria(ctx, db.EsquecerCacoMemoriaParams{TenantID: tenant, ID: id, UsuarioID: usuario})
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%s memória do Caco: %w", o.Acao, err)
	}
	return nil
}

// ListarMemorias é a tela "O que o Caco lembra": as da pessoa, as do escritório ou as duas.
func (n *Interno) ListarMemorias(ctx context.Context, quem sessao.Identidade, escopo string) ([]CacoMemoria, error) {
	ms, err := db.New(n.pool).ListarCacoMemoriasTela(ctx, db.ListarCacoMemoriasTelaParams{TenantID: quem.TenantID,
		UsuarioID: quem.UsuarioID, Escopo: escopo})
	if err != nil {
		return nil, fmt.Errorf("listar memórias do Caco: %w", err)
	}
	out := make([]CacoMemoria, 0, len(ms))
	for _, m := range ms {
		out = append(out, cacoMemoriaDe(db.CacoMemoria{ID: m.ID, UsuarioID: m.UsuarioID, Tipo: m.Tipo, Texto: m.Texto,
			ClienteID: m.ClienteID, CriadaEm: m.CriadaEm, AtualizadaEm: m.AtualizadaEm}, m.UsuarioNome.String))
	}
	return out, nil
}

// EditarMemoria corrige texto e tipo; vazio mantém o que era. De outra pessoa ou esquecida é ErrNaoEncontrada.
func (n *Interno) EditarMemoria(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, texto, tipo string) (CacoMemoria, error) {
	q := db.New(n.pool)
	if texto == "" || tipo == "" { // PATCH parcial: completa com o que era
		ms, err := n.ListarMemorias(ctx, quem, "todas")
		if err != nil {
			return CacoMemoria{}, err
		}
		i := slices.IndexFunc(ms, func(m CacoMemoria) bool { return m.ID == id.String() })
		if i < 0 {
			return CacoMemoria{}, ErrNaoEncontrada
		}
		texto, tipo = cmp.Or(texto, ms[i].Texto), cmp.Or(tipo, ms[i].Tipo)
	}
	m, err := q.AtualizarCacoMemoria(ctx, db.AtualizarCacoMemoriaParams{TenantID: quem.TenantID, ID: id,
		UsuarioID: quem.UsuarioID, Tipo: tipo, Texto: texto})
	if errors.Is(err, pgx.ErrNoRows) {
		return CacoMemoria{}, ErrNaoEncontrada
	}
	if err != nil {
		return CacoMemoria{}, fmt.Errorf("editar memória do Caco: %w", err)
	}
	return cacoMemoriaDe(m, ""), nil
}

// EsquecerMemoria marca a memória esquecida; repetir não é erro (204), de outra pessoa ou escritório é ErrNaoEncontrada.
func (n *Interno) EsquecerMemoria(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) error {
	q := db.New(n.pool)
	linhas, err := q.EsquecerCacoMemoria(ctx, db.EsquecerCacoMemoriaParams{TenantID: quem.TenantID, ID: id, UsuarioID: quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("esquecer memória do Caco: %w", err)
	}
	if linhas > 0 {
		return nil
	}
	existe, err := q.ExisteCacoMemoria(ctx, db.ExisteCacoMemoriaParams{TenantID: quem.TenantID, ID: id, UsuarioID: quem.UsuarioID})
	if err != nil {
		return fmt.Errorf("esquecer memória do Caco: %w", err)
	}
	if !existe {
		return ErrNaoEncontrada
	}
	return nil
}
