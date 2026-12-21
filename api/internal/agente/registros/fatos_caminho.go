package registros

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/agente/fatos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// errFatosInterno é a falha do próprio caminho novo (um pânico em qualquer ponto dele): quem chama volta ao caminho de hoje.
var errFatosInterno = errors.New("registros: falha interna do caminho dos fatos")

// turnoFatos é o que o caminho novo guarda num pedido: só evidências, nunca tenant (vem de p.Quem).
type turnoFatos struct {
	evs []fatos.Evidencia
	an  []fatos.Anotacao // anotações do caminho antes do responder (troca de base)
}

// motivoAbandonado marca, na auditoria, que as consultas anteriores foram do caminho novo abandonado: o caminho de hoje
// refaz o pedido e grava as dele, e a auditoria precisa distinguir as duas.
const motivoAbandonado = "fatos_abandonado:caminho_antigo"

// responderFatos é o caminho da decisão 036: o modelo consulta e chama responder; os fatos, a recusa e o rodapé são
// escritos pelo código a partir das evidências. Erro do modelo volta como hoje; um pânico em qualquer ponto do
// caminho novo (laço, evidência, rastreio, intenção, composição) vira errFatosInterno, auditado como abandonado.
func (a *Agente) responderFatos(ctx context.Context, p equipe.Pedido) (r equipe.Resposta, err error) {
	defer func() {
		if x := recover(); x != nil {
			r, err = equipe.Resposta{}, fmt.Errorf("%w: pânico (%T)", errFatosInterno, x) // o valor pode ter dado: só o tipo
		}
		if errors.Is(err, errFatosInterno) {
			equipe.Anotar(ctx, equipe.Registro{Ferramenta: fatos.FerramentaResponder.Nome, Resultado: equipe.ResultadoErro, Motivo: motivoAbandonado})
		}
	}()
	return a.rodarFatos(ctx, p)
}

func (a *Agente) rodarFatos(ctx context.Context, p equipe.Pedido) (equipe.Resposta, error) {
	ctx, cancelar := context.WithTimeout(ctx, equipe.Timeout)
	defer cancelar()
	t := &turnoFatos{}
	base := sinalDe(ultimaPergunta(p.Mensagens))
	if base.ambigua { // ambiguidade relevante de base: esclarecer antes de consultar uma base inadequada
		equipe.Anotar(ctx, equipe.Registro{Ferramenta: fatos.FerramentaResponder.Nome, Resultado: equipe.ResultadoOk, Motivo: "base_ambigua"})
		return equipe.Resposta{Texto: FraseBaseAmbigua}, nil
	}
	chamar := a.chamadorFatos(p, t, base)
	pedido := equipe.Pedir(promptFatos, append(Ferramentas(p.Quem.Papel), fatos.FerramentaResponder), p)
	fim := fatos.FerramentaResponder.Nome
	texto, entrada, uso, usadas, err := equipe.LacoAte(ctx, a.modelo, pedido, chamar, equipe.MaxPassos, fim)
	novaTentativa := false
	for i := 0; err == nil && len(t.evs) == 0 && i < maxNovasTentativas; i++ {
		pedido.Mensagens = comInstrucao(pedido.Mensagens, texto)
		var u ia.Uso
		var us []string
		texto, entrada, u, us, err = equipe.LacoAte(ctx, a.modelo, pedido, chamar, equipe.MaxPassos, fim)
		uso, usadas, novaTentativa = somarUso(uso, u), juntar(usadas, us), true
	}
	r := equipe.Resposta{Ferramentas: usadas, Uso: uso}
	if err != nil && (!novaTentativa || len(t.evs) > 0) {
		return r, err
	}
	// a nova tentativa que falha sem nenhuma consulta é a mesma falta de consulta: nunca erro nem ausência concluída
	t.evs = comRecusaDoRastreio(t.evs, p.Quem.Papel, p.Mensagens)
	if len(t.evs) == 0 {
		anotarResponder(ctx, nil, 0, "sem_evidencia")
		r.Texto = FraseFalhaSemConsulta
		return r, nil
	}
	r.Texto = t.compor(ctx, p, entrada, texto)
	return r, nil
}

// chamadorFatos roda as ferramentas como o chamador de hoje (validação e auditoria em Chamar, repetição idêntica
// reaproveitada, limite do turno) e guarda cada resultado novo como evidência, com o [n] dela no que vai ao modelo.
// A base vem do código (comBasePadrao): histórica por padrão, a atual só com sinal de atual na pergunta.
func (a *Agente) chamadorFatos(p equipe.Pedido, t *turnoFatos, base sinalDeBase) func(context.Context, ia.Chamada) ia.Resultado {
	f := novasFeitas()
	return func(ctx context.Context, c ia.Chamada) ia.Resultado {
		c, trocou := comBasePadrao(c, base)
		if trocou {
			t.an = juntarAnotacao(t.an, "base_padrao_historica")
		}
		k, temChave := chaveDe(c)
		if res, ok := f.resultados[k]; temChave && ok {
			return res
		}
		if f.consultas >= maxConsultas {
			return equipe.Recusar(ctx, c.Nome, p.Quem.TenantID, "Limite de consultas deste pedido atingido: responda com o que já veio.")
		}
		f.consultas++
		res, av := a.Chamar(ctx, p.Quem, c)
		if !slices.ContainsFunc(Ferramentas(p.Quem.Papel), func(x ia.Ferramenta) bool { return x.Nome == c.Nome }) {
			return res // ferramenta desconhecida: recusada em Chamar, não vira evidência
		}
		if permissoesMudaram(res) {
			clear(f.resultados)
			t.invalidar()
		}
		if instrucaoAoModelo(res) {
			return res // pedido de correção ao modelo: não houve consulta, não vira evidência
		}
		e := evidenciaDe(len(t.evs)+1, c.Nome, c.Entrada, res)
		e.Avisos = juntar(e.Avisos, av)
		t.evs = append(t.evs, e)
		res = marcarDado(comMarcaDeFonte(res, e.N))
		if res.Erro {
			res.Conteudo = fmt.Sprintf("Fonte [%d]. ", e.N) + res.Conteudo
		}
		if temChave && reaproveitavel(res) {
			f.resultados[k] = res
		}
		return res
	}
}

// invalidar tira o dado das evidências obtidas antes de as permissões mudarem: nada lido com a permissão antiga vira
// fato; a parte sai como falha técnica, e a consulta refeita ganha outro [n].
func (t *turnoFatos) invalidar() {
	for i, e := range t.evs {
		if e.Recusa != nil {
			continue
		}
		t.evs[i] = fatos.Evidencia{N: e.N, Tipo: fatos.TipoRecusa, Dominio: e.Dominio, Entidade: e.Entidade, Ferramenta: e.Ferramenta,
			Base: e.Base, Recusa: &fatos.Recusa{Classe: fatos.RecusaFalhaTecnica, Frase: FraseFalhaConsulta}}
	}
}

// compor lê o responder e escreve o texto; a frase da interpretação é do pacote fatos, a partir do modelo escolhido
// e da evidência que o sustenta (pré-condição falha: a interpretação é omitida). No fallback, livre (o texto que o modelo escreveu
// sem chamar responder) só diz o que foi pedido (fatos_intencao.go).
func (t *turnoFatos) compor(ctx context.Context, p equipe.Pedido, entrada []byte, livre string) string {
	resp, an := t.lerResposta(entrada)
	an = append(slices.Clone(t.an), an...)
	var esq pedidoDoEsquema
	var fontes []int // no fallback, todas: os avisos vão para a primeira evidência com resultado
	if resp != nil {
		esq, fontes = camposDoEsquema(entrada), resp.Fontes
		t.evs = comCampoNaoResolvido(t.evs, esq, fontes)
		an = append(an, esq.anotacoes()...)
	}
	pedidos, acervo := t.intencao(resp, livre)
	pedidos = juntar(pedidos, esq.resolvidos) // LerResposta descarta o nome fora da chave: aqui ele volta resolvido
	if esq.naoResolvidos > 0 && len(esq.resolvidos) == 0 {
		pedidos = []string{fatos.CampoSoIdentificacao} // nenhum campo pedido resolveu: só a identificação, nunca a ficha
	}
	interpretacao := "ausente"
	if resp != nil && resp.Interpretacao != nil {
		interpretacao = "modelo=" + resp.Interpretacao.Modelo
	}
	t.evs = comAcervo(t.evs, acervo || esq.naoResolvidos > 0, fontes)
	voc := vocabularioRegistros()
	semente := sementeDe(p.Mensagens)
	texto, an2 := fatos.Compor(t.evs, resp, voc, fatos.Opcoes{Admin: p.Quem.Papel == sessao.Admin, Semente: semente,
		Formatar: func(e fatos.Evidencia, campos []string) []fatos.Fato {
			return fatos.Formatar(e, juntar(slices.Clone(campos), pedidos), voc, semente)
		}})
	anotarResponder(ctx, resp, len(t.evs), interpretacao)
	logarAnotacoes(ctx, append(an, an2...))
	return texto
}

// lerResposta devolve nil (fallback: todas as evidências viram fatos) se o modelo não chamou responder ou mandou um
// ato inválido.
func (t *turnoFatos) lerResposta(entrada []byte) (*fatos.Resposta, []fatos.Anotacao) {
	if entrada == nil {
		return nil, []fatos.Anotacao{{Motivo: "sem_responder"}}
	}
	r, an := fatos.LerResposta(entrada, t.evs)
	if r.Ato == "" {
		return nil, append(an, fatos.Anotacao{Motivo: "responder_invalido"})
	}
	return &r, an
}

// sementeDe escolhe a variação do texto: hash da pergunta, para a mesma pergunta soar igual; a pergunta não sai daqui.
func sementeDe(ms []ia.Mensagem) string {
	var s string
	if len(ms) > 0 {
		s = ms[len(ms)-1].Texto
	}
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:8])
}

// anotarResponder audita o responder (decisão 036): ato, número de fontes e o destino da interpretação; nada da pergunta.
func anotarResponder(ctx context.Context, r *fatos.Resposta, evidencias int, interpretacao string) {
	ato, fontes := "fallback", evidencias
	if r != nil {
		ato, fontes = r.Ato, len(r.Fontes)
	}
	equipe.Anotar(ctx, equipe.Registro{Ferramenta: fatos.FerramentaResponder.Nome, Resultado: equipe.ResultadoOk, Itens: fontes,
		Motivo: "ato=" + ato + ";interpretacao=" + interpretacao})
}

func logarAnotacoes(ctx context.Context, an []fatos.Anotacao) {
	motivos := make([]string, 0, len(an))
	for _, a := range an {
		motivos = append(motivos, a.Motivo)
	}
	if len(motivos) > 0 {
		slog.InfoContext(ctx, "agente_interno.registros.fatos", "anotacoes", strings.Join(motivos, ","))
	}
}

func juntarAnotacao(an []fatos.Anotacao, motivo string) []fatos.Anotacao {
	if slices.ContainsFunc(an, func(a fatos.Anotacao) bool { return a.Motivo == motivo }) {
		return an
	}
	return append(an, fatos.Anotacao{Motivo: motivo})
}

// juntar acrescenta a a os itens de b que ainda não estão nele.
func juntar(a, b []string) []string {
	for _, s := range b {
		if s != "" && !slices.Contains(a, s) {
			a = append(a, s)
		}
	}
	return a
}
