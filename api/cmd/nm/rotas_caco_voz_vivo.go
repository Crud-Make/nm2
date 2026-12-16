package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	mcpleis "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Conversa por voz ao vivo com o Caco (spec 081): sessão efêmera da Realtime API, ferramentas de leitura e a transcrição.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		o := fala.NovoOpenAI(d.m.chaves.Fonte().De(chaves.OpenAI), &http.Client{})
		teto := tetoInterno(d.cfg, d.pool)
		acervo := buscaHibrida(d.pool, d.m, mcpleis.Novo(d.cfg.LeisMCPURL, nil), mcpleis.Novo(d.cfg.MCPBrasilURL, nil))
		situacao := contextoDoCaco(d.cfg, d.pool, d.m.agenda)
		v := cacoproativo.VozAoVivo{
			Persona: equipe.ContextoInterno,
			Conversa: func(ctx context.Context, quem sessao.Identidade) (string, error) {
				c, _, err := chat.AbrirConversaDoAgente(ctx, d.pool, d.usuarios.Nomes, quem)
				return c.ID, err
			},
			Nome: func(ctx context.Context, quem sessao.Identidade) string {
				ns, _ := d.usuarios.Nomes(ctx, quem.TenantID, []pgtype.UUID{quem.UsuarioID})
				if n := ns[quem.UsuarioID]; n != "" {
					return n
				}
				return "uma pessoa da equipe"
			},
			Memorias: func(ctx context.Context, a cacoproativo.Alvo) ([]string, error) {
				ms, err := orquestrador.MemoriasContexto(ctx, d.pool, a.Tenant, a.Responsavel, 40)
				r := make([]string, len(ms))
				for i, m := range ms {
					r[i] = m.Tipo + ": " + m.Texto
				}
				return r, err
			},
			Situacao: func(ctx context.Context, a cacoproativo.Alvo) (string, error) { return situacao(ctx, a, time.Now()) },
			Acervo: func(ctx context.Context, t pgtype.UUID, pergunta string) (string, error) {
				ctx, cancelar := context.WithTimeout(ctx, 30*time.Second)
				defer cancelar()
				ts, err := acervo(ctx, t, pgtype.UUID{}, "", pergunta)
				if len(ts) == 0 {
					return "Nada encontrado no acervo.", err
				}
				var b strings.Builder
				for _, x := range ts {
					fmt.Fprintf(&b, "[%s] %s\n", x.Fonte, x.Conteudo)
				}
				return b.String(), err
			},
			Chave:     o.SessaoAoVivo,
			Estourado: teto.Estourado,
		}
		return append(v.Rotas(d.usuarios.Validador()), chat.RotasFalasAoVivo(d.usuarios.Validador(), d.pool, d.usuarios.Nomes, gastoDaVozAoVivo(d))...)
	})
}

// gastoDaVozAoVivo soma o custo da sessão ao vivo (a Realtime API cobra a chave da Central direto do navegador):
// exato pelo usage que o navegador mandou, estimado pelas falas se ele não veio ou veio incoerente.
func gastoDaVozAoVivo(d dependencias) func(context.Context, sessao.Identidade, []chat.FalaAoVivo, *fala.UsoAoVivo) {
	return func(ctx context.Context, quem sessao.Identidade, falas []chat.FalaAoVivo, uso *fala.UsoAoVivo) {
		if uso != nil {
			if c, ok := fala.CentavosDoUso(*uso); ok {
				agente.SomarGastoIA(ctx, d.pool, quem.TenantID, d.cfg.IATetoMensalDolares, "voz_ao_vivo", c)
				return
			}
		}
		fs := make([]fala.FalaDaSessao, len(falas))
		for i, f := range falas {
			fs[i] = fala.FalaDaSessao{DoModelo: f.Papel == "caco", Texto: f.Texto}
		}
		agente.SomarGastoIA(ctx, d.pool, quem.TenantID, d.cfg.IATetoMensalDolares, "voz_ao_vivo", fala.CentavosAoVivo(fs))
	}
}
