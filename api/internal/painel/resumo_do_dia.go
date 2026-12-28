package painel

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

const (
	prazoResumo    = 30 * time.Second
	maxTokensDia   = 600
	maxAvisosResum = 200
)

// ErrResumoIndisponivel vira 503: sem chave, teto do mês estourado ou provedor fora.
var ErrResumoIndisponivel = errors.New("painel: resumo do dia indisponível")

// ResumoDoDia é o schema ResumoDoDia do contrato.
type ResumoDoDia struct {
	Texto    string     `json:"texto"`
	GeradoEm time.Time  `json:"geradoEm"`
	Itens    ItensDoDia `json:"itens"`
}

// ItensDoDia são as contagens que entram no resumo.
type ItensDoDia struct {
	Audiencias          int `json:"audiencias"`
	Prazos              int `json:"prazos"`
	Tarefas             int `json:"tarefas"`
	Movimentacoes       int `json:"movimentacoes"`
	ConversasAguardando int `json:"conversasAguardando"`
}

// Resumidor gera o Resumo Inteligente do Dia com o modelo da plataforma e o teto de gasto do tenant (como a IA Jurídica).
type Resumidor struct {
	Banco    Banco
	Nomes    Nomes
	Modelo   ia.Modelo
	TemChave func(ctx context.Context) bool
	Teto     func(ctx context.Context, quem sessao.Identidade) bool
	Somar    func(ctx context.Context, quem sessao.Identidade, centavos float64)

	// shortcut: cache em memória do processo (some no restart e não é dividido entre réplicas); vira tabela se houver mais de uma réplica.
	cache sync.Map
}

// resumoGuardado leva as tarefas que foram à IA com o título: se a pessoa deixa de ver uma, o texto não vale mais.
type resumoGuardado struct {
	ResumoDoDia
	citadas []pgtype.UUID
}

func citadas(p Juridico) []pgtype.UUID {
	var ids []pgtype.UUID
	for _, t := range p.MinhasPendentes {
		var id pgtype.UUID
		if t.Titulo != tarefa.TituloOculto && id.Scan(t.TarefaID) == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// Ver devolve o resumo de hoje (São Paulo) de quem pede; refazer ignora o guardado.
func (s *Resumidor) Ver(ctx context.Context, quem sessao.Identidade, refazer bool) (ResumoDoDia, error) {
	agora := time.Now()
	chave := quem.TenantID.String() + "/" + quem.UsuarioID.String() + "/" + agora.In(fusoSP).Format(time.DateOnly)
	if v, ok := s.cache.Load(chave); ok && !refazer {
		g := v.(resumoGuardado)
		ocultas, err := tarefa.Ocultas(ctx, s.Banco, quem, g.citadas)
		if err != nil {
			return ResumoDoDia{}, err
		}
		if len(ocultas) == 0 {
			return g.ResumoDoDia, nil
		}
	}
	if s.Modelo == nil || !s.TemChave(ctx) || s.Teto(ctx, quem) {
		return ResumoDoDia{}, ErrResumoIndisponivel
	}
	p, err := VerJuridico(ctx, s.Banco, s.Nomes, quem, agora)
	if err != nil {
		return ResumoDoDia{}, err
	}
	avisos, err := aviso.Listar(ctx, s.Banco, quem, false, maxAvisosResum)
	if err != nil {
		return ResumoDoDia{}, fmt.Errorf("avisos do resumo: %w", err)
	}
	itens := contarItens(p, avisos)
	ctxIA, cancelar := context.WithTimeout(ctx, prazoResumo)
	defer cancelar()
	r, err := s.Modelo.Conversar(ctxIA, pedidoDoDia(p, itens))
	s.Somar(context.WithoutCancel(ctx), quem, r.Uso.CustoCentavos)
	slog.InfoContext(ctx, "painel: resumo do dia", "tenant_id", quem.TenantID.String(), "entrada", r.Uso.Entrada,
		"saida", r.Uso.Saida, "custo_centavos", r.Uso.CustoCentavos)
	if err != nil {
		return ResumoDoDia{}, fmt.Errorf("%w: %w", ErrResumoIndisponivel, err)
	}
	out := ResumoDoDia{Texto: strings.TrimSpace(r.Texto), GeradoEm: agora.UTC(), Itens: itens}
	s.cache.Store(chave, resumoGuardado{ResumoDoDia: out, citadas: citadas(p)})
	return out, nil
}

// contarItens tira as contagens do painel jurídico e dos avisos abertos de quem pede.
func contarItens(p Juridico, avisos []aviso.Aviso) ItensDoDia {
	it := ItensDoDia{Audiencias: len(p.AudienciasHoje), Prazos: int(p.Contadores.PrazoFatal), Tarefas: int(p.Contadores.Pendentes)}
	for _, a := range avisos {
		switch a.Tipo {
		case aviso.MovimentacaoAConferir:
			it.Movimentacoes++
		case aviso.ConversaAguardando:
			it.ConversasAguardando++
		}
	}
	return it
}
