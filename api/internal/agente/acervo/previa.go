package acervo

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// previa é o que as buscas trouxeram, a primeira feita antes do modelo; falhou separa a busca que não rodou da que não achou
// nada, naoLidas são as leituras do NM que falharam e não deram certo depois, e aviso diz o que a busca deixou de consultar.
type previa struct {
	trechos  []Trecho
	falhou   bool
	naoLidas map[string]bool
	aviso    string
}

type chaveReserva struct{}

var errBuscaDemorou = errors.New("a busca antecipada passou do prazo")

// SoComTrechos marca o pedido de quem só quer a resposta do acervo se a busca antecipada trouxe algo em até espera (spec 113,
// item 4): sem trecho, volta o texto fixo na hora, sem chamar o modelo.
func SoComTrechos(ctx context.Context, espera time.Duration) context.Context {
	return context.WithValue(ctx, chaveReserva{}, espera)
}

// Antecipar começa a busca da pergunta já, em paralelo com o classificador do orquestrador; a função devolvida
// responde com esses trechos no prompt.
func (a *Agente) Antecipar(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, pergunta string) func(context.Context, equipe.Pedido) (equipe.Resposta, error) {
	ch := make(chan previa, 1)
	busca, desistir := context.WithCancelCause(ctx)
	go func() { ch <- a.buscarPrevia(busca, quem, pasta, pergunta) }()
	return func(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
		espera, reserva := ctx.Value(chaveReserva{}).(time.Duration)
		if !reserva {
			return a.responder(ctx, p, <-ch)
		}
		pv := previa{falhou: true}
		select {
		case pv = <-ch:
		case <-time.After(espera):
			desistir(errBuscaDemorou)
		}
		if len(pv.trechos) == 0 {
			return equipe.Resposta{Texto: pv.fechar("", false, p.Mensagens), Aviso: pv.aviso}, nil
		}
		return a.responder(ctx, p, pv)
	}
}

// buscarPrevia busca a pergunta inteira; falha ou pergunta vazia vira nenhum trecho (o modelo ainda pode buscar).
func (a *Agente) buscarPrevia(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, pergunta string) previa {
	if pergunta == "" {
		return previa{}
	}
	if r := []rune(pergunta); len(r) > 1000 {
		pergunta = string(r[:1000])
	}
	ts, aviso, err := a.buscarMaterial(ctx, quem, pasta, "", pergunta)
	// a prévia é uma consulta de fato: entra no registro; a que a resposta de outra área encerrou não é erro (spec 115, item 12)
	if err == nil || !errors.Is(context.Cause(ctx), context.Canceled) {
		equipe.Registrar(ctx, ConsultarAcervo.Nome, ts, err)
	}
	if err != nil {
		return previa{falhou: true}
	}
	return previa{trechos: ts, aviso: aviso}
}

// buscarMaterial busca com a visão de quem pede e separa o aviso, que não conta como material achado nem como fonte.
func (a *Agente) buscarMaterial(ctx context.Context, quem sessao.Identidade, pasta pgtype.UUID, cliente, pergunta string) (material []Trecho, aviso string, err error) {
	ts, err := a.buscar(daDirecao(ctx, quem), quem.TenantID, pasta, cliente, pergunta)
	material = make([]Trecho, 0, len(ts))
	for _, t := range ts {
		if t.Aviso {
			aviso = t.Conteudo
			continue
		}
		material = append(material, t)
	}
	return preparar(material), aviso, err
}

const buscaForaDoAr = "A busca feita no acervo antes desta resposta falhou: sem outra que dê certo, diga que ele não foi consultado, nunca que não tem."

// notaDoAviso conta ao modelo o que não foi consultado; na resposta, quem diz o aviso é o código (fechar). Com a busca fora do
// ar e o dado vindo de outra ferramenta, o modelo diria que o acervo não tem.
func (pv previa) notaDoAviso() string {
	if pv.falhou {
		return "\n\n" + buscaForaDoAr
	}
	if pv.aviso == "" {
		return ""
	}
	return "\n\n" + pv.aviso + " O sistema já diz isso à pessoa: não repita, e não cite julgado que não esteja nos trechos."
}

// semLeitura diz se a leitura do NM falhou: sem nada achado, "não encontrei" seria falso.
func semLeitura(c ia.Chamada, r ia.Resultado) bool {
	return c.Nome == VerHistoricoDoCliente.Nome && r.Conteudo == naoLeuCliente || c.Nome == VerTarefaClickUp.Nome && r.Conteudo == naoLeuTarefa
}

// anotar guarda a leitura que falhou; só a mesma leitura, refeita com sucesso, apaga a falha: a vazia de outra não prova que não há (spec 117).
func (pv *previa) anotar(c ia.Chamada, falhou bool) {
	var e struct{ Assunto string } // ver_operacao lê coisas diferentes por assunto
	_ = json.Unmarshal(c.Entrada, &e)
	qual := c.Nome + " " + e.Assunto
	if !falhou {
		delete(pv.naoLidas, qual)
		return
	}
	if pv.naoLidas == nil {
		pv.naoLidas = map[string]bool{}
	}
	pv.naoLidas[qual] = true
}

// fechar é o texto que vai à pessoa: sem material achado, o texto fixo, seja o que for que o modelo escreveu; com ele, as
// fontes no fim. O aviso vai junto nos dois.
func (pv previa) fechar(texto string, achou bool, conversa []ia.Mensagem) string {
	comFonte := achou && texto != SemAcervo
	switch {
	case !achou && (pv.falhou || len(pv.naoLidas) > 0):
		texto = SemBusca
	case !achou:
		texto = semAcervo(conversa)
	}
	if pv.aviso != "" {
		texto = semBlocoDeFontes(texto) + "\n\n" + pv.aviso
	}
	if comFonte {
		return comFontes(texto, pv.trechos)
	}
	return texto
}

// anteriorVale completa o SemAcervo quando a conversa já tem resposta com fonte: a busca vazia não a desmente.
const anteriorVale = " Isso não muda o que já respondi nesta conversa com fonte."

// semAcervo é o SemAcervo desta conversa.
func semAcervo(mensagens []ia.Mensagem) string {
	for _, m := range mensagens {
		if m.Papel == ia.PapelAssistente && strings.Contains(m.Texto, equipe.RodapeFontes) {
			return SemAcervo + anteriorVale
		}
	}
	return SemAcervo
}
