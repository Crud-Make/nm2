package coordenador

import (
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

// consultar roda o agente da área com a identidade de quem perguntou, a pasta aberta e só a pergunta escrita aqui.
func (v *vez) consultar(ctx context.Context, c ia.Chamada) ia.Resultado {
	tenant := v.p.Quem.TenantID
	if c.Nome != NomeDaFerramenta {
		return equipe.Recusar(ctx, equipe.Desconhecida, tenant, "Ferramenta desconhecida.")
	}
	var e struct{ Area, Pergunta string }
	lida := json.Unmarshal(c.Entrada, &e) == nil
	i := slices.IndexFunc(v.a.areas, func(a Area) bool { return a.Nome == e.Area })
	e.Pergunta = strings.TrimSpace(e.Pergunta)
	if !lida || i < 0 || e.Pergunta == "" || utf8.RuneCountInString(e.Pergunta) > maxPergunta {
		return equipe.Recusar(ctx, c.Nome, tenant, "Informe uma área da lista e a pergunta, até 1000 caracteres.")
	}
	area, prazo := v.a.areas[i], min(prazoDaConsulta, resta(ctx))
	if prazo < minimo {
		return equipe.Recusar(ctx, c.Nome, tenant, "Não há mais tempo para consultar: responda com o que já tem.")
	}
	if !v.reservar(area) {
		return equipe.Recusar(ctx, c.Nome, tenant, "Acabaram as consultas desta pergunta: responda com o que já tem.")
	}
	ctx, cancelar := context.WithTimeout(ctx, prazo)
	defer cancelar()
	inicio := time.Now()
	r, err := area.Responder(v.ctxDaArea(ctx, area), equipe.Pedido{Quem: v.p.Quem, Agora: v.p.Agora, ClienteID: v.p.ClienteID,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: e.Pergunta}}})
	slog.InfoContext(ctx, "agente_interno.consulta_de_area", "tenant_id", tenant.String(), "area", area.Nome,
		"dur_ms", time.Since(inicio).Milliseconds(), "erro", err)
	return v.devolver(ctx, area, r, err)
}

// reservar conta a consulta e mostra o andamento; false é ter passado do teto da pergunta.
func (v *vez) reservar(area Area) bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.consultas >= MaxConsultas {
		return false
	}
	v.consultas++
	if !slices.Contains(v.rotulos, area.Rotulo) {
		v.rotulos = append(v.rotulos, area.Rotulo)
	}
	v.a.andamento("Consultando " + strings.Join(v.rotulos, ", ") + "…")
	return true
}

// ctxDaArea dá à área um portão só dela, que só lê, e tira o texto parcial: o que a tela mostra é a resposta final.
func (v *vez) ctxDaArea(ctx context.Context, area Area) context.Context {
	ctx = equipe.ComPortao(ctx, &equipe.Portao{Dominio: area.Nome, Teto: equipe.NivelConsultivo, SoLeitura: true, Suspenso: v.suspenso})
	return ia.ComParcial(equipe.ComLeitura(ctx, v.leitura), nil)
}

// devolver soma o que a área usou e passa só o texto dela, como conteúdo de fora; proposta ou ação dela não segue.
func (v *vez) devolver(ctx context.Context, area Area, r equipe.Resposta, err error) ia.Resultado {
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
	registro := equipe.Registro{Ferramenta: NomeDaFerramenta, Resultado: equipe.ResultadoErro, Fontes: []string{area.Nome}}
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
		equipe.Negar(ctx, NomeDaFerramenta, equipe.MotivoInstrucaoEmConteudo, []string{area.Nome})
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
