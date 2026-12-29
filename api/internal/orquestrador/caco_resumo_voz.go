package orquestrador

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// EventoVozEncerrada é o fim da conversa por voz ao vivo; a chave conversa:sessão faz o resumo sair uma vez só.
var EventoVozEncerrada = eventos.Declarar("agente_interno.voz_encerrada.v1")

// NomeAssinanteResumoVoz é a chave de idempotência da entrega ao job do resumo.
const NomeAssinanteResumoVoz = "orquestrador.caco_resumo_voz"

const (
	minFalasResumo = 3 // ligação mais curta não vira resumo
	prazoResumoVoz = 60 * time.Second
)

const instrucoesDoResumoVoz = `Você é o Caco, o assistente do escritório de advocacia. Leia a transcrição de uma ligação por voz entre a
pessoa e você e devolva SÓ um JSON: {"resumo":"...","pendencias":["..."]}.
"resumo" em markdown, em português, com as seções que tiverem conteúdo, nesta ordem:
**Assuntos**, **Decisões**, **Tarefas e providências** (cada uma com responsável e prazo quando ditos) e **Perguntas em aberto**.
Só o que foi dito, sem inventar. "pendencias": até 5 tarefas ou pendências da ligação, cada uma em uma frase de até 300
caracteres com responsável e prazo quando ditos; nenhuma: [].`

// ResumirVoz é o assinante em job de agente_interno.voz_encerrada.v1: o modelo rápido resume as últimas falas da
// ligação, o Caco grava "Resumo da ligação" na conversa e as pendências viram memória. Falha da IA não repete o job; com
// o Caco suspenso (spec 092) não faz nada.
func (n *Memorias) ResumirVoz(ctx context.Context, r eventos.Recebido) error {
	usuario, conversa := r.Dados.ID("usuarioId"), r.Dados.ID("conversaId")
	qtd, _ := strconv.Atoi(r.Dados["falas"])
	if !usuario.Valid || !conversa.Valid || qtd < minFalasResumo || n.teto.Estourado(ctx, r.TenantID) {
		return nil
	}
	if suspenso, err := agente.CacoSuspenso(ctx, n.pool, r.TenantID); err != nil || suspenso {
		return err
	}
	semNomes := func(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) { return nil, nil }
	// shortcut: só a página mais recente (50 falas); ligação maior resume o fim, paginar se aparecer
	p, err := chat.LerMensagens(ctx, n.pool, semNomes, r.TenantID, conversa, pgtype.UUID{})
	if err != nil {
		return fmt.Errorf("falas para o resumo da voz: %w", err)
	}
	ms := p.Itens[max(0, len(p.Itens)-qtd):]
	if len(ms) < minFalasResumo {
		return nil
	}
	res, uso, err := resumirLigacao(ctx, n.modelo, transcricaoDaVoz(ms))
	n.teto.somarDe(ctx, r.TenantID, "resumo_voz", uso.CustoCentavos)
	if err != nil {
		slog.WarnContext(ctx, "caco.resumo_voz_falhou", "tenant_id", r.TenantID.String(), "erro", err)
		return nil
	}
	var origem pgtype.UUID
	err = eventos.EmTransacao(ctx, n.pool, func(tx pgx.Tx) error {
		m, err := chat.ResponderComoAgente(ctx, tx, r.TenantID, conversa, "**Resumo da ligação**\n\n"+res.Resumo, pgtype.UUID{})
		if err != nil {
			return err
		}
		return origem.Scan(m.ID)
	})
	if err != nil {
		return fmt.Errorf("gravar resumo da voz: %w", err)
	}
	// a pendência fica com a pessoa: da ligação não se sabe se leu tarefa privada (055-A1), então não vai a cliente nem escritório
	// depois do resumo gravado, erro de memória só loga: repetir o job duplicaria a mensagem
	for _, t := range res.Pendencias {
		if err := n.aplicarMemoria(ctx, r.TenantID, usuario, origem, operacaoDeMemoria{Acao: "lembrar", Tipo: "pendencia", Texto: t}); err != nil {
			slog.WarnContext(ctx, "caco.resumo_voz_memoria", "tenant_id", r.TenantID.String(), "erro", err)
		}
	}
	slog.InfoContext(ctx, "caco.resumiu_voz", "tenant_id", r.TenantID.String(), "falas", len(ms), "pendencias", len(res.Pendencias))
	return nil
}

func transcricaoDaVoz(ms []chat.Mensagem) string {
	var b strings.Builder
	for _, m := range ms {
		quem := "Pessoa"
		if m.DoAgente {
			quem = "Caco"
		}
		fmt.Fprintf(&b, "%s: %s\n", quem, m.Texto)
	}
	return b.String()
}

type resumoDeLigacao struct {
	Resumo     string   `json:"resumo"`
	Pendencias []string `json:"pendencias"`
}

func resumirLigacao(ctx context.Context, modelo ia.Modelo, transcricao string) (resumoDeLigacao, ia.Uso, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazoResumoVoz)
	defer cancelar()
	resp, err := modelo.Conversar(ctx, ia.Pedido{Modelo: ia.ModeloRapido, Estavel: instrucoesDoResumoVoz, MaxTokens: 8192,
		Esforco: ia.EsforcoBaixo, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: transcricao}}})
	if err != nil {
		return resumoDeLigacao{}, resp.Uso, fmt.Errorf("modelo do resumo da voz: %w", err)
	}
	r, err := lerResumoDeLigacao(resp.Texto)
	return r, resp.Uso, err
}

// lerResumoDeLigacao valida a saída: resumo não vazio, até 5 pendências curtas.
func lerResumoDeLigacao(saida string) (resumoDeLigacao, error) {
	ini, fim := strings.Index(saida, "{"), strings.LastIndex(saida, "}")
	if ini < 0 || fim < ini {
		return resumoDeLigacao{}, fmt.Errorf("saída do resumo sem JSON")
	}
	var r resumoDeLigacao
	if err := json.Unmarshal([]byte(saida[ini:fim+1]), &r); err != nil {
		return resumoDeLigacao{}, fmt.Errorf("ler saída do resumo: %w", err)
	}
	if r.Resumo = strings.TrimSpace(r.Resumo); r.Resumo == "" {
		return resumoDeLigacao{}, fmt.Errorf("resumo da voz vazio")
	}
	var ps []string
	for _, p := range r.Pendencias {
		if p = strings.TrimSpace(p); p != "" && utf8.RuneCountInString(p) <= textoMaxMemoria && len(ps) < memoriasPorTroca {
			ps = append(ps, p)
		}
	}
	r.Pendencias = ps
	return r, nil
}
