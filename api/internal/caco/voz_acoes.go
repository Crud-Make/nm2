package caco

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// AcaoDeVoz é uma escrita que a voz só faz depois do "sim" falado: Preparar valida e resolve (sem gravar) e devolve
// o resumo a ler de volta e o que gravar; fazer nil = resumo é o motivo da recusa, para o Caco dizer.
type AcaoDeVoz struct {
	Papel    sessao.Papel
	Preparar func(ctx context.Context, quem sessao.Identidade, args map[string]any) (resumo string, fazer func(context.Context) (string, error), err error)
}

// TTLProposta é quanto a proposta espera o "sim".
const TTLProposta = 5 * time.Minute

// Propostas guarda as propostas por usuário; o zero vale.
// shortcut: em memória do processo, some no restart e não vale com mais de uma réplica; passar ao Redis quando escalar.
type Propostas struct {
	mu sync.Mutex
	m  map[string]*proposta
}

type proposta struct {
	mu              sync.Mutex
	tenant, usuario pgtype.UUID
	expira          time.Time
	resumo          string // o que o Caco tem de ler em voz alta antes do sim
	fazer           func(context.Context) (string, error)
	feito           bool
	resultado       string
}

func (ps *Propostas) guardar(quem sessao.Identidade, resumo string, fazer func(context.Context) (string, error), agora time.Time) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	id := hex.EncodeToString(b[:])
	ps.mu.Lock()
	defer ps.mu.Unlock()
	if ps.m == nil {
		ps.m = map[string]*proposta{}
	}
	for k, p := range ps.m {
		if agora.After(p.expira) {
			delete(ps.m, k)
		}
	}
	ps.m[id] = &proposta{tenant: quem.TenantID, usuario: quem.UsuarioID, expira: agora.Add(TTLProposta), resumo: resumo, fazer: fazer}
	return id
}

// confirmar grava uma vez só, e só se ouviu achar o sim da pessoa: a segunda confirmação devolve o mesmo resultado; erro
// deixa tentar de novo.
func (ps *Propostas) confirmar(ctx context.Context, quem sessao.Identidade, id string, agora time.Time,
	ouviu func(context.Context, sessao.Identidade, *proposta) (bool, error)) string {
	ps.mu.Lock()
	p := ps.m[id]
	ps.mu.Unlock()
	if p == nil || p.tenant != quem.TenantID || p.usuario != quem.UsuarioID || agora.After(p.expira) {
		return "Essa proposta não existe ou passou de 5 minutos; nada foi gravado. Proponha de novo."
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.feito {
		return p.resultado
	}
	ok, err := ouviu(ctx, quem, p)
	if err == nil && !ok {
		slog.InfoContext(ctx, "caco.voz_ao_vivo.confirmacao_recusada", "tenant_id", quem.TenantID.String())
		return naoOuviOSim
	}
	var r string
	if err == nil {
		r, err = p.fazer(ctx)
	}
	if err != nil {
		slog.WarnContext(ctx, "caco.voz_ao_vivo.confirmar", "tenant_id", quem.TenantID.String(), "erro", err)
		return "Não consegui gravar agora; nada foi feito. Diga isso."
	}
	p.feito, p.resultado = true, r
	return r
}

func (v VozAoVivo) acoesDoPapel(p sessao.Papel) []any {
	var tipos []any
	for t, a := range v.Acoes {
		if p.Alcanca(a.Papel) {
			tipos = append(tipos, t)
		}
	}
	return tipos
}

// ferramentasDeAcao: propor_acao e confirmar_acao, só com algum tipo liberado para o papel.
func (v VozAoVivo) ferramentasDeAcao(p sessao.Papel) []fala.FerramentaAoVivo {
	tipos := v.acoesDoPapel(p)
	if len(tipos) == 0 {
		return nil
	}
	s := map[string]any{"type": "string"}
	return []fala.FerramentaAoVivo{
		{Tipo: "function", Nome: "propor_acao", Descricao: "Propõe uma escrita (nada é gravado): criar_prazo (cnj, data AAAA-MM-DD, texto), criar_tarefa (titulo, prazo AAAA-MM-DD opcional), " +
			"criar_pendencia (cliente: nome, CPF ou CNJ da pasta; texto) ou pedir_minuta (contato: nome; titulo; instrucao). Devolve o resumo e o id.",
			Parametros: map[string]any{"type": "object", "required": []string{"tipo"}, "properties": map[string]any{"tipo": map[string]any{"type": "string", "enum": tipos},
				"cnj": s, "data": s, "texto": s, "titulo": s, "prazo": s, "cliente": s, "contato": s, "instrucao": s}}},
		{Tipo: "function", Nome: "confirmar_acao", Descricao: "Grava a proposta. Só depois que a pessoa disse sim ao resumo lido em voz alta.",
			Parametros: map[string]any{"type": "object", "required": []string{"id"}, "properties": map[string]any{"id": s}}},
	}
}

func (v VozAoVivo) propor(ctx context.Context, quem sessao.Identidade, args map[string]any) (string, error) {
	tipo, _ := args["tipo"].(string)
	a, ok := v.Acoes[tipo]
	if !ok || !quem.Papel.Alcanca(a.Papel) {
		return "Essa ação não está liberada para você.", nil
	}
	resumo, fazer, err := a.Preparar(ctx, quem, args)
	if err != nil || fazer == nil {
		return resumo, err
	}
	id := v.Propostas.guardar(quem, resumo, fazer, time.Now())
	return "Proposta " + id + ": " + resumo + "\nLeia isto de volta e pergunte se confirma. Só com o sim chame confirmar_acao com id " + id + ".", nil
}
