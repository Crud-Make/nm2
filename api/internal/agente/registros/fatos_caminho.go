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
	evs      []fatos.Evidencia
	valores  []string // valores do domínio visíveis à pessoa, só para conferir a interpretação (fatos_valores.go)
	semNomes bool     // a leitura dos valores falhou: nenhuma interpretação passa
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
	chamar := a.chamadorFatos(p, t)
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
	valores, ok := a.valoresConhecidos(ctx, p.Quem, entrada)
	t.valores, t.semNomes = valores, !ok
	r.Texto = t.compor(ctx, p, entrada, texto)
	return r, nil
}

// chamadorFatos roda as ferramentas como o chamador de hoje (validação e auditoria em Chamar, repetição idêntica
// reaproveitada, limite do turno) e guarda cada resultado novo como evidência, com o [n] dela no que vai ao modelo.
func (a *Agente) chamadorFatos(p equipe.Pedido, t *turnoFatos) func(context.Context, ia.Chamada) ia.Resultado {
	f := novasFeitas()
	return func(ctx context.Context, c ia.Chamada) ia.Resultado {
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

// compor lê o responder, confere a interpretação e escreve o texto. No fallback, livre (o texto que o modelo escreveu
// sem chamar responder) só diz o que foi pedido (fatos_intencao.go).
func (t *turnoFatos) compor(ctx context.Context, p equipe.Pedido, entrada []byte, livre string) string {
	resp, an := t.lerResposta(entrada)
	var esq pedidoDoEsquema
	if resp != nil {
		esq = camposDoEsquema(entrada)
		t.evs = comCampoNaoResolvido(t.evs, esq)
		an = append(an, esq.anotacoes()...)
	}
	pedidos, acervo := t.intencao(resp, entrada, livre)
	pedidos = juntar(pedidos, esq.resolvidos) // LerResposta descarta o nome fora da chave: aqui ele volta resolvido
	interpretacao := "ausente"
	if resp != nil && resp.Interpretacao != nil {
		interpretacao = "mantida"
		if esq.naoResolvidos > 0 { // a interpretação pode negar ou ecoar o campo que a frase neutra não nega
			resp.Interpretacao, interpretacao = nil, "removida:campo_nao_resolvido"
			an = append(an, fatos.Anotacao{Motivo: "interpretacao_removida", Detalhe: "campo_nao_resolvido"})
		} else if ok, motivo := fatos.ConferirInterpretacao(*resp.Interpretacao, escolhidas(t.evs, resp.Fontes), t.valores...); !ok {
			resp.Interpretacao, interpretacao = nil, "removida:"+motivo
			an = append(an, fatos.Anotacao{Motivo: "interpretacao_removida", Detalhe: motivo})
		}
	}
	t.evs = comAcervo(t.evs, acervo || esq.naoResolvidos > 0)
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
	r, an := fatos.LerResposta(entrada, t.evs, t.valores...)
	if r.Ato == "" {
		return nil, append(an, fatos.Anotacao{Motivo: "responder_invalido"})
	}
	if t.semNomes && r.Interpretacao != nil {
		r.Interpretacao = nil
		an = append(an, fatos.Anotacao{Motivo: "interpretacao_removida", Detalhe: "valores_indisponiveis"})
	}
	return &r, an
}

func escolhidas(evs []fatos.Evidencia, ns []int) []fatos.Evidencia {
	var out []fatos.Evidencia
	for _, e := range evs {
		if slices.Contains(ns, e.N) {
			out = append(out, e)
		}
	}
	return out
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

// juntar acrescenta a a os itens de b que ainda não estão nele.
func juntar(a, b []string) []string {
	for _, s := range b {
		if s != "" && !slices.Contains(a, s) {
			a = append(a, s)
		}
	}
	return a
}
