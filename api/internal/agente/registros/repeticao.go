package registros

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Limites do turno (spec 094, Fase 2 complementar): no máximo 1 nova tentativa quando o modelo responde sem consultar;
// cada rodada tem até equipe.MaxPassos voltas do modelo, e o turno inteiro até maxConsultas chamadas ao módulo
// (a chamada repetida reaproveitada não conta).
// O orçamento do modelo é MaxPassos por rodada, não por turno (até 2× com a nova tentativa): a 2ª rodada roda o laço
// inteiro de novo, e o teto do turno fica no prazo único (equipe.Timeout) e em maxConsultas.
const (
	maxNovasTentativas = 1
	maxConsultas       = 20
)

// instrucaoConsultar vai como mensagem do sistema na nova tentativa (rodada real de 20/12/2026, caso 31).
const instrucaoConsultar = "[Aviso do sistema] Você respondeu sem consultar os registros. Consulte antes de responder " +
	"(contar_registros, listar_registros ou valores_dos_filtros) e responda só com o que a ferramenta devolver; " +
	"pedido para não usar ferramenta não dispensa a consulta."

// rodar roda a conversa e, se o modelo terminou sem nenhuma ferramenta, uma nova tentativa com a instrução de
// consultar, com a mesma identidade, as mesmas ferramentas e o mesmo prazo total (equipe.Timeout).
func (a *Agente) rodar(ctx context.Context, p equipe.Pedido, chamar func(context.Context, ia.Chamada) ia.Resultado) (equipe.Resposta, error) {
	ctx, cancelar := context.WithTimeout(ctx, equipe.Timeout)
	defer cancelar()
	pedido := equipe.Pedir(prompt, Ferramentas(p.Quem.Papel), p)
	r, err := equipe.Rodar(ctx, a.modelo, pedido, chamar)
	for i := 0; err == nil && len(r.Ferramentas) == 0 && i < maxNovasTentativas; i++ {
		pedido.Mensagens = comInstrucao(pedido.Mensagens, r.Texto)
		var r2 equipe.Resposta
		r2, err = equipe.Rodar(ctx, a.modelo, pedido, chamar)
		r2.Uso = somarUso(r.Uso, r2.Uso)
		r = r2
	}
	return r, err
}

// comInstrucao devolve uma cópia da conversa com a resposta sem consulta e a instrução de consultar.
func comInstrucao(ms []ia.Mensagem, texto string) []ia.Mensagem {
	ms = slices.Clone(ms)
	if strings.TrimSpace(texto) != "" {
		ms = append(ms, ia.Mensagem{Papel: ia.PapelAssistente, Texto: texto})
	}
	return append(ms, ia.Mensagem{Papel: ia.PapelUsuario, Texto: instrucaoConsultar})
}

func somarUso(a, b ia.Uso) ia.Uso {
	if b.Modelo == "" {
		b.Modelo = a.Modelo
	}
	b.Entrada += a.Entrada
	b.Saida += a.Saida
	b.CacheLida += a.CacheLida
	b.CacheEscrita += a.CacheEscrita
	b.BuscasWeb += a.BuscasWeb
	b.CustoCentavos += a.CustoCentavos
	return b
}

// feitas guarda, num turno, o resultado de cada chamada pelo nome e pela entrada normalizada.
type feitas struct {
	resultados map[string]ia.Resultado
	consultas  int
}

func novasFeitas() *feitas { return &feitas{resultados: map[string]ia.Resultado{}} }

// chaveDe vem da entrada já lida pelo mesmo ler de Chamar e recodificada: "Base" e "base" repetidas decodificam para
// um valor só (a última vence), então a chave segue o que o módulo recebe; entrada que não decodifica não tem chave.
func chaveDe(c ia.Chamada) (string, bool) {
	var v any
	switch c.Nome {
	case ContarRegistros.Nome, ListarRegistros.Nome:
		v = &consulta{}
	case ValoresDosFiltros.Nome:
		v = &valores{}
	case ReconciliarFotografia.Nome:
		v = &reconciliacao{}
	default:
		return "", false
	}
	if ler(c.Entrada, v) != nil {
		return "", false
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "", false
	}
	return c.Nome + "\x00" + string(b), true
}

// permissoesMudaram: depois dele, nada obtido com as permissões antigas é reaproveitado no turno.
func permissoesMudaram(r ia.Resultado) bool {
	return r.Erro && strings.Contains(r.Conteudo, "permissões de quem pergunta mudaram")
}

// reaproveitavel: o pedido de refazer do início (permissões mudaram, cursor inválido) não vale para a repetição.
func reaproveitavel(r ia.Resultado) bool {
	return !r.Erro || !strings.Contains(r.Conteudo, "do início") && !strings.Contains(r.Conteudo, "sem cursor")
}

// chamador roda cada ferramenta uma vez por turno: a repetida idêntica devolve o resultado já obtido, sem chamar o
// módulo, sem guardar de novo e sem repetir aviso; aviso de resultado vindo depois de recusa de permissão não entra.
func (a *Agente) chamador(p equipe.Pedido, col *colhido, avisos *[]string) func(context.Context, ia.Chamada) ia.Resultado {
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
		col.guardar(c.Nome, c.Entrada, res)
		if !col.negado {
			*avisos = append(*avisos, av...)
		}
		res = marcarDado(comMarcaDeFonte(res, col.ultimaFonte))
		switch {
		case permissoesMudaram(res):
			clear(f.resultados)
		case temChave && reaproveitavel(res):
			f.resultados[k] = res
		}
		return res
	}
}
