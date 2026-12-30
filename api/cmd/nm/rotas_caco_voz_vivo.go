package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/analise"
	"github.com/Crud-Make/nm2/api/internal/agente/ensino"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/leis"
	"github.com/Crud-Make/nm2/api/internal/agente/processos"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria/dossie"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/plataforma/chaves"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	mcpleis "github.com/Crud-Make/nm2/api/internal/plataforma/leis"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// leisDaVoz é o leis-mcp (decisão 032) visto pela voz; *mcpleis.Cliente cumpre.
type leisDaVoz interface {
	Chamar(ctx context.Context, ferramenta string, args map[string]any) (string, error)
}

const leiNaoAchada = "Não achei isso na base de legislação. Diga que não achou e não cite artigo, número nem prazo de memória."

// textoDaLei consulta o leis-mcp: ler_artigo com norma e artigo; buscar_texto com pergunta; buscar_norma só com norma.
// O texto do servidor já traz norma, artigo, vigência e o link oficial; vai cortado para caber na fala.
func textoDaLei(ctx context.Context, l leisDaVoz, pergunta, norma, artigo string) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, mcpleis.Prazo)
	defer cancelar()
	ferramenta, args := "buscar_norma", map[string]any{"referencia": norma, "limite": 3}
	switch {
	case norma != "" && artigo != "":
		ferramenta, args = "ler_artigo", map[string]any{"norma": norma, "artigo": artigo}
	case pergunta != "":
		ferramenta, args = "buscar_texto", map[string]any{"consulta": pergunta, "limite": 3}
		if norma != "" {
			args["norma"] = norma
		}
	}
	txt, err := l.Chamar(ctx, ferramenta, args)
	if leis.CorrigirNorma(args, err) {
		txt, err = l.Chamar(ctx, ferramenta, args)
	}
	equipe.Registrar(ctx, "buscar_lei", txt, err) // aqui, porque a falha vira frase e ninguém mais a vê
	switch {
	case errors.Is(err, mcpleis.ErrFerramenta):
		return leiNaoAchada, nil
	case err != nil:
		slog.WarnContext(ctx, "caco.voz_ao_vivo.buscar_lei", "erro", err)
		return "A base de legislação não respondeu agora. Diga que não conseguiu consultar a lei e não cite de memória.", nil
	case strings.TrimSpace(txt) == "":
		return leiNaoAchada, nil
	}
	lido := equipe.Delimitar(ctx, "buscar_lei", pgtype.UUID{}, "legislação oficial", ia.Resultado{Conteudo: txt})
	return cacoproativo.Cortar(lido.Conteudo, 1500) + "\nCite a norma, o artigo e a fonte acima; nada além disso.", nil
}

// leiDaVoz é a ferramenta buscar_lei da voz; sem o servidor de leis, diz que está desligada.
func leiDaVoz(leis *mcpleis.Cliente) func(ctx context.Context, pergunta, norma, artigo string) (string, error) {
	return func(ctx context.Context, pergunta, norma, artigo string) (string, error) {
		if leis == nil {
			return equipe.Recusar(ctx, "buscar_lei", pgtype.UUID{}, "A consulta de legislação está desligada; diga que não consegue consultar a lei agora e não cite de memória.").Conteudo, nil
		}
		return textoDaLei(ctx, leis, pergunta, norma, artigo)
	}
}

// Conversa por voz ao vivo com o Caco (spec 081): sessão efêmera da Realtime API, ferramentas de leitura e a transcrição.
func init() {
	registrar(func(d dependencias) []rota.Rota {
		return append(vozAoVivoDoCaco(d).Rotas(d.usuarios.Validador()), chat.RotasFalasAoVivo(d.usuarios.Validador(), d.pool, d.usuarios.Nomes, gastoDaVozAoVivo(d))...)
	})
}

// vozAoVivoDoCaco liga a voz às mesmas leituras, memórias e escritas do Caco de texto.
func vozAoVivoDoCaco(d dependencias) cacoproativo.VozAoVivo {
	leis := mcpleis.Novo(d.cfg.LeisMCPURL, nil)
	v := cacoproativo.VozAoVivo{
		Persona: equipe.ContextoInterno,
		Nomes:   d.usuarios.Nomes,
		Portao: func(ctx context.Context, t pgtype.UUID) *equipe.Portao {
			return agente.PortaoDoCaco(ctx, d.pool, t, "")
		},
		Conversa: func(ctx context.Context, quem sessao.Identidade) (string, error) {
			c, _, err := chat.AbrirConversaDoAgente(ctx, d.pool, d.usuarios.Nomes, quem)
			return c.ID, err
		},
		Memorias: memoriasDaVoz(d),
		Falas: func(ctx context.Context, quem sessao.Identidade, conversa string, desde time.Time) ([]fala.FalaDaSessao, error) {
			return chat.FalasDesde(ctx, d.pool, quem, conversa, desde)
		},
		Acervo:    acervoDaVoz(d, leis).BuscarPorVoz,
		Registrar: orquestrador.GravarRegistro(d.pool),
		Lei:       leiDaVoz(leis),
		Leituras:  leiturasDaVoz(d),
		Acoes:     acoesDaVoz(d),
		Propostas: &cacoproativo.Propostas{},
		Ligacoes:  &cacoproativo.Ligacoes{},
		Chave:     fala.NovoOpenAI(d.m.chaves.Fonte().De(chaves.OpenAI), &http.Client{}).SessaoAoVivo,
		Estourado: tetoInterno(d.cfg, d.pool).Estourado,
	}
	memorias := orquestrador.NovasMemorias(d.pool, d.m.modelo, tetoInterno(d.cfg, d.pool), pessoasDoCaco(d.pool))
	v.Leituras = append(v.Leituras, v.Lembrar(ensino.Lembrar, memorias.LembrarDaVoz))
	return v
}

func memoriasDaVoz(d dependencias) func(context.Context, cacoproativo.Alvo, string) ([]string, error) {
	return func(ctx context.Context, a cacoproativo.Alvo, assunto string) ([]string, error) {
		ms, err := orquestrador.MemoriasContexto(ctx, d.pool, a.Leitor(), assunto, 40, nomesDaEquipe)
		r := make([]string, len(ms))
		for i, m := range ms {
			r[i] = m.Linha
		}
		return r, err
	}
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

// leiturasDaVoz liga à voz as leituras do Caco de texto: Operação, Processos e o histórico do cliente para todos (cada um lê o que
// vê na tela), o Drive só para Gestor (como o acervo).
func leiturasDaVoz(d dependencias) []cacoproativo.Leitura {
	op := analise.New(d.pool, nil, nil, nil, nil).ComOperacao(novoOperador(d.pool, d.usuarios, d.m.agenda))
	ls := []cacoproativo.Leitura{{Papel: sessao.Atendente, Ferramentas: analise.FerramentasDeLeitura, Executar: op.ExecutarLeitura},
		{Papel: sessao.Atendente, Ferramentas: processos.FerramentasDeLeitura, Executar: processos.NovaEquipe(d.pool, nil).ComRelatorio(d.usuarios.Nomes).ComPessoas(d.usuarios.Equipe).ExecutarLeitura},
		{Papel: sessao.Atendente, Ferramentas: []ia.Ferramenta{acervo.VerHistoricoDoCliente},
			Executar: acervo.New(nil, nil).ComHistoricoDoCliente(func(ctx context.Context, quem sessao.Identidade, cliente string) (any, error) {
				h, err := dossie.Ler(ctx, d.pool, quem, cliente)
				return h.ParaVoz(), err
			}).ExecutarLeitura}}
	if dr, err := moduloDrive(d.cfg, d.pool, d.m.base); err == nil {
		ac := acervoDeQuem{acervo.New(nil, nil).ComDrive(dr).ComLeitura(leitorSemCorrecaoPrivada{dr, d.pool})}
		ls = append(ls, cacoproativo.Leitura{Papel: sessao.Gestor, Ferramentas: acervo.FerramentasDeLeitura, Executar: ac.ExecutarLeitura})
	}
	return ls
}

// acervoDaVoz é a busca do acervo do Caco de texto para a voz: a simples, sem documento inteiro, porque a fala é curta.
func acervoDaVoz(d dependencias, leis *mcpleis.Cliente) acervoDeQuem {
	naBase := func(ctx context.Context, t, cliente pgtype.UUID, pergunta string, limite int) (conhecimento.Resultado, error) {
		return d.m.base.BuscarDoCliente(ctx, t, cliente, "", pergunta, limite, false)
	}
	return acervoDeQuem{acervo.New(buscaHibrida(d.pool, d.m, leis, mcpleis.Novo(d.cfg.MCPBrasilURL, nil), semCorrecaoPrivada(d.pool, naBase)), nil)}
}
