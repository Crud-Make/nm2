package caco

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Executar roda uma ferramenta de leitura no tenant de quem pediu, com prazo, e devolve o texto cortado para o modelo.
func (v VozAoVivo) Executar(ctx context.Context, quem sessao.Identidade, nome string, args map[string]any) (string, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazoFerramenta)
	defer cancelar()
	r, err := v.executar(ctx, quem, nome, args)
	if err == nil && ctx.Err() != nil {
		return naoConsegui, nil
	}
	return Cortar(r, maxResultado), err
}

// executar registra toda chamada (spec 092, regra 4): a ferramenta que não anotou nada por conta própria é anotada aqui.
func (v VozAoVivo) executar(ctx context.Context, quem sessao.Identidade, nome string, args map[string]any) (string, error) {
	var anotou atomic.Bool // a busca do acervo anota de mais de uma goroutine
	if v.Registrar != nil {
		ctx = equipe.ComRegistro(ctx, func(ctx context.Context, r equipe.Registro) { anotou.Store(true); v.Registrar(ctx, quem, r) })
	}
	for _, f := range v.ferramentas(quem.Papel) {
		if f.Nome != nome {
			continue
		}
		if v.Portao != nil {
			pt := v.Portao(ctx, quem.TenantID)
			if pt.Suspenso {
				equipe.Negar(ctx, nome, equipe.MotivoSuspenso, nil)
				return "O Caco está suspenso pela administração; diga isso e não faça nada.", nil
			}
			ctx = equipe.ComPortao(ctx, pt)
		}
		// confirmar_acao é o aceite humano dito em voz depois de ouvir o resumo: o mesmo papel do clique no cartão.
		if nome != "confirmar_acao" && !equipe.Permite(ctx, nome, v.nivel(nome)) {
			equipe.Negar(ctx, nome, equipe.MotivoNivelBloqueado, nil)
			return "Isso eu não posso fazer: está acima do que o escritório liberou para o Caco. Ofereça uma proposta.", nil
		}
		r, err := v.executarPermitida(ctx, quem, nome, args)
		if !anotou.Load() {
			equipe.Registrar(ctx, nome, r, err)
		}
		return r, err
	}
	equipe.Recusar(ctx, equipe.Desconhecida, quem.TenantID, "")
	return "", ErrFerramentaDesconhecida
}

// nivel é o nível da ferramenta da voz: as leituras fixas 1, propor_acao 2 e as leituras de outro agente o da definição.
func (v VozAoVivo) nivel(nome string) int {
	if nome == "propor_acao" {
		return equipe.NivelAssistente
	}
	for _, f := range FerramentasAoVivo {
		if f.Nome == nome {
			return equipe.NivelConsultivo
		}
	}
	for _, l := range v.Leituras {
		for _, f := range l.Ferramentas {
			if f.Nome == nome {
				return f.Nivel
			}
		}
	}
	return 0
}

func (v VozAoVivo) executarPermitida(ctx context.Context, quem sessao.Identidade, nome string, args map[string]any) (string, error) {
	a := Alvo{Tenant: quem.TenantID, Responsavel: quem.UsuarioID, Papel: quem.Papel}
	switch nome {
	case "buscar_acervo":
		p, _ := args["pergunta"].(string)
		if strings.TrimSpace(p) == "" {
			return equipe.Recusar(ctx, nome, quem.TenantID, "Diga o que buscar.").Conteudo, nil
		}
		return v.Acervo(ctx, quem, p)
	case "buscar_lei":
		p, _ := args["pergunta"].(string)
		n, _ := args["norma"].(string)
		art, _ := args["artigo"].(string)
		if strings.TrimSpace(p+n) == "" {
			return equipe.Recusar(ctx, nome, quem.TenantID, "Diga a lei ou o artigo a buscar.").Conteudo, nil
		}
		return v.Lei(ctx, strings.TrimSpace(p), strings.TrimSpace(n), strings.TrimSpace(art))
	case "propor_acao":
		return v.propor(ctx, quem, args)
	case "confirmar_acao":
		id, _ := args["id"].(string)
		return v.Propostas.confirmar(ctx, quem, id, time.Now(), v.ouviuOSim), nil
	case "memorias":
		assunto, _ := args["assunto"].(string)
		ms, err := v.Memorias(ctx, a, assunto)
		equipe.Registrar(ctx, nome, ms, err)
		if len(ms) == 0 {
			return "Nada guardado.", err
		}
		return "- " + strings.Join(ms, "\n- "), err
	}
	entrada, _ := json.Marshal(args) // veio de JSON
	for _, l := range v.Leituras {
		if r, ok := l.Executar(ctx, quem, nome, entrada); ok {
			if r.Erro && ctx.Err() != nil {
				return naoConsegui, nil
			}
			return r.Conteudo, nil
		}
	}
	return "", ErrFerramentaDesconhecida
}
