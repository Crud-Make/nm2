package coordenador

import (
	"cmp"
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// consultar roda o agente da área com a identidade de quem perguntou, a pasta aberta e só a pergunta escrita aqui. Na
// preparar_acao, a área só propõe, e o cartão dela vira o da resposta.
func (v *vez) consultar(ctx context.Context, c ia.Chamada) ia.Resultado {
	tenant, agir := v.p.Quem.TenantID, c.Nome == NomeDaAcao && v.podeAgir
	if c.Nome != NomeDaFerramenta && !agir {
		return equipe.Recusar(ctx, equipe.Desconhecida, tenant, "Ferramenta desconhecida.")
	}
	area, texto, ok := v.ler(c, agir)
	if !ok {
		return equipe.Recusar(ctx, c.Nome, tenant, "Informe uma área da lista e o texto para ela, até 1000 caracteres.")
	}
	prazo := min(prazoDaConsulta, resta(ctx))
	if prazo < minimo {
		return equipe.Recusar(ctx, c.Nome, tenant, "Não há mais tempo para consultar: responda com o que já tem.")
	}
	if agir && v.travou() {
		equipe.Negar(ctx, c.Nome, equipe.MotivoInstrucaoEmConteudo, nil)
		return ia.Resultado{Conteudo: equipe.TravaDaOrdem, Erro: true}
	}
	if recusa := v.reservar(area, agir); recusa != "" {
		return equipe.Recusar(ctx, c.Nome, tenant, recusa)
	}
	ctx, cancelar := context.WithTimeout(ctx, prazo)
	defer cancelar()
	inicio, pt := time.Now(), v.portaoDaArea(area, agir)
	// Sem o texto parcial da área: o que a tela mostra é a resposta final.
	r, err := area.Responder(ia.ComParcial(equipe.ComLeitura(equipe.ComPortao(ctx, pt), v.leitura), nil),
		equipe.Pedido{Quem: v.p.Quem, Conta: v.p.Conta, Agora: v.p.Agora, ClienteID: v.p.ClienteID, Leituras: v.p.Leituras,
			Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: texto}}})
	slog.InfoContext(ctx, "agente_interno.consulta_de_area", "tenant_id", tenant.String(), "area", area.Nome, "acao", agir,
		"dur_ms", time.Since(inicio).Milliseconds(), "erro", err)
	v.anotarOrdem(pt.LeuOrdem || ia.OrdemQueTrava.MatchString(r.Texto))
	res := v.devolver(ctx, c.Nome, area, r, err)
	if agir {
		return v.guardarCartao(cmp.Or(r.Acao, pt.Proposta), r.Proposta, res)
	}
	return res
}

// anotarOrdem leva para a pergunta a trava que a consulta pôs só no portão da área.
func (v *vez) anotarOrdem(leu bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.leuOrdem = v.leuOrdem || leu
}

func (v *vez) travou() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.leuOrdem
}

// ler acha a área e o texto da chamada; ação só na área que propõe.
func (v *vez) ler(c ia.Chamada, agir bool) (Area, string, bool) {
	var e struct{ Area, Pergunta, Pedido string }
	lida := json.Unmarshal(c.Entrada, &e) == nil
	if agir {
		e.Pergunta = e.Pedido
	}
	i := slices.IndexFunc(v.a.areas, func(a Area) bool { return a.Nome == e.Area && (!agir || a.Propoe != "") })
	e.Pergunta = strings.TrimSpace(e.Pergunta)
	if !lida || i < 0 || e.Pergunta == "" || utf8.RuneCountInString(e.Pergunta) > maxPergunta {
		return Area{}, "", false
	}
	return v.a.areas[i], e.Pergunta, true
}

// reservar conta a consulta ou a ação e mostra o andamento; devolve a recusa de quem passou do teto da pergunta.
func (v *vez) reservar(area Area, agir bool) (recusa string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	switch {
	case agir && v.agiu:
		return "Só uma ação por pergunta, e ela já foi tratada; diga à pessoa para pedir a outra em seguida."
	case agir:
		v.agiu = true
		v.a.andamento("Preparando a ação em " + area.Rotulo + "…")
		return ""
	case v.consultas >= MaxConsultas:
		return "Acabaram as consultas desta pergunta: siga com o que já tem."
	}
	v.consultas++
	if !slices.Contains(v.rotulos, area.Rotulo) {
		v.rotulos = append(v.rotulos, area.Rotulo)
	}
	v.a.andamento("Consultando " + strings.Join(v.rotulos, ", ") + "…")
	return ""
}

// portaoDaArea é só dela: na consulta, só lê; na ação, só propõe, com o teto, a pasta e o anexo do pedido.
func (v *vez) portaoDaArea(area Area, agir bool) *equipe.Portao {
	if !agir {
		return &equipe.Portao{Dominio: area.Nome, Teto: equipe.NivelConsultivo, SoLeitura: true, Suspenso: v.fora.Suspenso}
	}
	return &equipe.Portao{Dominio: area.Nome, Teto: v.fora.Teto, SoPropoe: true, Suspenso: v.fora.Suspenso,
		Anexo: v.fora.Anexo, Cliente: v.fora.Cliente}
}

// guardarCartao fica com o cartão que a área montou, também quando o modelo dela falhou depois, e diz ao coordenador o que houve.
func (v *vez) guardarCartao(a *equipe.Acao, p *equipe.PropostaNova, res ia.Resultado) ia.Resultado {
	if a == nil && p == nil {
		res.Conteudo = "Nenhum cartão foi montado; diga à pessoa o que faltou.\n" + res.Conteudo
		return res
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.acao, v.proposta = a, p
	if res.Erro {
		res = ia.Resultado{}
	}
	res.Conteudo = "O cartão está pronto abaixo da resposta; nada foi feito ainda e só acontece quando a pessoa confirmar.\n" + res.Conteudo
	return res
}

// devolver soma o que a área usou e passa só o texto dela, como conteúdo de fora; o que ela propôs numa consulta não segue.
func (v *vez) devolver(ctx context.Context, ferramenta string, area Area, r equipe.Resposta, err error) ia.Resultado {
	corpo, rodape, _ := strings.Cut(r.Texto, equipe.RodapeFontes)
	v.mu.Lock()
	v.custo += r.Uso.CustoCentavos
	v.ferramentas = append(v.ferramentas, r.Ferramentas...)
	for l := range strings.SplitSeq(rodape, "\n") {
		if err == nil && strings.HasPrefix(l, "- ") && !slices.Contains(v.fontes, l) {
			v.fontes = append(v.fontes, l)
		}
	}
	v.mu.Unlock()
	registro := equipe.Registro{Ferramenta: ferramenta, Resultado: equipe.ResultadoErro, Fontes: []string{area.Nome}}
	corpo = strings.TrimSpace(corpo)
	if err != nil || corpo == "" {
		equipe.Anotar(ctx, registro)
		motivo := "não respondeu agora"
		if ctx.Err() != nil {
			motivo = "demorou demais"
		}
		return ia.Resultado{Conteudo: "A área " + area.Nome + " " + motivo + ": diga à pessoa o que não deu para ver.", Erro: true}
	}
	registro.Resultado, registro.Itens = equipe.ResultadoOk, 1
	equipe.Anotar(ctx, registro)
	conteudo, ordem := ia.Conteudo("área "+area.Nome, corpo)
	if ordem { // segue como dado (spec 092, regra 7)
		equipe.Negar(ctx, ferramenta, equipe.MotivoInstrucaoEmConteudo, []string{area.Nome})
	}
	return ia.Resultado{Conteudo: conteudo}
}

// comFontes troca o rodapé que o modelo tenha escrito pelas fontes que as áreas consultaram.
func (v *vez) comFontes(texto string) string {
	corpo, _, _ := strings.Cut(texto, equipe.RodapeFontes)
	corpo = strings.TrimSpace(corpo)
	if len(v.fontes) == 0 || corpo == "" {
		return corpo
	}
	return corpo + "\n\n" + equipe.RodapeFontes + "\n" + strings.Join(v.fontes, "\n")
}
