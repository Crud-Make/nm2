package reuniaovenda

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const prazoAnalise = 90 * time.Second

// EventoAnalisada sai quando a análise da reunião é gravada (x-agente analisar_reuniao_venda).
var EventoAnalisada = eventos.Declarar("reuniao_venda.analisada.v1")

// instrucoes segue a análise de venda do NM ONE (edge function analyze-sales-call).
const instrucoes = `Você analisa a transcrição de uma reunião de venda de um escritório de advocacia com um potencial cliente.
Use só o que está na transcrição; não invente. Português do Brasil.
Responda SÓ com um JSON, sem texto fora dele, neste formato:
{"resumo":"3 a 5 frases","pontosFortes":["..."],
"qualificacao":{"orcamento":"quanto pode pagar ou null","decisor":"quem decide ou null","necessidade":"o que precisa ou null","prazo":"para quando ou null"},"objecoes":["objeção do cliente e como foi tratada"],
"proximosPassos":["..."],"tarefasSugeridas":[{"titulo":"ação concreta de follow-up","prazo":"AAAA-MM-DD ou null"}]}
No máximo 8 itens por lista.`

// Analisador chama o modelo com o teto de gasto do tenant, como o resumo do dia.
type Analisador struct {
	Banco    Banco
	Modelo   ia.Modelo
	TemChave func(ctx context.Context) bool
	Teto     func(ctx context.Context, quem sessao.Identidade) bool
	Somar    func(ctx context.Context, quem sessao.Identidade, centavos float64)
}

// Analisar gera a análise da transcrição e grava; sem transcrição é ErrConflito. Refazer sobrescreve.
func (a *Analisador) Analisar(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) (Reuniao, error) {
	r, err := Ver(ctx, a.Banco, quem.TenantID, id)
	if err != nil {
		return r, err
	}
	if r.Transcricao == nil {
		return r, ErrConflito
	}
	if a.Modelo == nil || !a.TemChave(ctx) || a.Teto(ctx, quem) {
		return r, ErrIndisponivel
	}
	ctxIA, cancelar := context.WithTimeout(ctx, prazoAnalise)
	defer cancelar()
	resp, err := a.Modelo.Conversar(ctxIA, ia.Pedido{Modelo: ia.ModeloConversa, Estavel: instrucoes, MaxTokens: 2000,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "Título: " + r.Titulo + "\n\nTranscrição:\n" + *r.Transcricao}}})
	a.Somar(context.WithoutCancel(ctx), quem, resp.Uso.CustoCentavos)
	slog.InfoContext(ctx, "reuniaovenda: análise", "tenant_id", quem.TenantID.String(), "custo_centavos", resp.Uso.CustoCentavos)
	if err != nil {
		return r, fmt.Errorf("%w: %w", ErrIndisponivel, err)
	}
	an, err := lerAnalise(resp.Texto)
	if err != nil {
		return r, fmt.Errorf("%w: %w", ErrIndisponivel, err)
	}
	err = eventos.EmTransacao(ctx, a.Banco, func(tx pgx.Tx) error {
		r, err = ler(tx.QueryRow(ctx, `UPDATE reunioes_venda SET analise = $3, analisada_em = now()
			WHERE tenant_id = $1 AND id = $2 RETURNING `+colunas, quem.TenantID, id, an))
		if err != nil {
			return fmt.Errorf("gravar análise: %w", err)
		}
		dados := eventos.Dados{"reuniaoId": id.String(), "contatoId": r.ContatoID.String()}
		chave := id.String() + "|" + r.AnalisadaEm.UTC().Format(time.RFC3339Nano)
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoAnalisada, Chave: chave, Dados: dados})
	})
	return r, err
}

// lerAnalise tira o JSON da resposta (tolera cerca de código) e garante listas não nulas.
func lerAnalise(texto string) (Analise, error) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return Analise{}, fmt.Errorf("resposta sem JSON")
	}
	var an Analise
	if err := json.Unmarshal([]byte(texto[ini:fim+1]), &an); err != nil {
		return Analise{}, fmt.Errorf("ler JSON da análise: %w", err)
	}
	for _, l := range []*[]string{&an.PontosFortes, &an.Objecoes, &an.ProximosPassos} {
		if *l == nil {
			*l = []string{}
		}
	}
	if an.Qualificacao != nil && *an.Qualificacao == (Bant{}) {
		an.Qualificacao = nil
	}
	sug := an.TarefasSugeridas[:0]
	for _, s := range an.TarefasSugeridas {
		if s.Prazo != nil {
			if _, err := time.Parse(time.DateOnly, *s.Prazo); err != nil {
				s.Prazo = nil
			}
		}
		if s.Titulo = strings.TrimSpace(s.Titulo); s.Titulo != "" {
			s.Aceita, s.TarefaID = false, nil
			sug = append(sug, s)
		}
	}
	an.TarefasSugeridas = append([]Sugestao{}, sug...)
	return an, nil
}
