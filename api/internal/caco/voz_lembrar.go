package caco

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	nomeLembrar = "lembrar"
	// prazoLembrar cobre a espera da fala e a leitura pelo modelo rápido; as outras ferramentas só consultam.
	prazoLembrar = 20 * time.Second
	// folgaDoLembrar deixa o "não guardou" sair antes de o prazo da ferramenta trocar a resposta por naoConsegui.
	folgaDoLembrar = 2 * time.Second
	falasDoPedido  = 8 // quantas falas da pessoa vão à leitura
)

const naoOuviOPedido = "Não guardei: a fala da pessoa com o pedido não chegou ou não tinha nada a lembrar. Diga que não guardou e peça para ela " +
	"repetir o que quer que você lembre. O que já voltou como guardado nesta ligação continua guardado."

// GuardarDaVoz lê nas falas da pessoa o que guardar, grava e diz de quem ficou; vazio sem erro = nada a lembrar nelas.
type GuardarDaVoz func(ctx context.Context, quem sessao.Identidade, conversa string, falas []fala.FalaDaSessao) ([]equipe.MemoriaGuardada, error)

// Ligacoes marca, por pessoa, quando a ligação em curso começou e quantas falas dela a ferramenta lembrar já leu.
// shortcut: em memória, como Propostas; se a API reinicia no meio da ligação, vale o que a pessoa disser depois. Guardar em
// tabela se houver mais de uma instância.
type Ligacoes struct {
	mu sync.Mutex
	de map[[2]pgtype.UUID]*ligacao
}

type ligacao struct {
	mu     sync.Mutex // uma chamada por vez: duas juntas guardariam a mesma fala duas vezes
	inicio time.Time
	lidas  int
}

// processoSubiu é o começo da ligação que já estava aberta quando a API reiniciou.
var processoSubiu = time.Now()

// abrir marca o começo da ligação; nil é a voz sem a ferramenta lembrar.
func (l *Ligacoes) abrir(quem sessao.Identidade) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.comecar(quem, time.Now())
}

// atual é a ligação em curso da pessoa.
func (l *Ligacoes) atual(quem sessao.Identidade) *ligacao {
	l.mu.Lock()
	defer l.mu.Unlock()
	if em := l.de[[2]pgtype.UUID{quem.TenantID, quem.UsuarioID}]; em != nil {
		return em
	}
	return l.comecar(quem, processoSubiu)
}

func (l *Ligacoes) comecar(quem sessao.Identidade, inicio time.Time) *ligacao {
	if l.de == nil {
		l.de = map[[2]pgtype.UUID]*ligacao{}
	}
	em := &ligacao{inicio: inicio}
	l.de[[2]pgtype.UUID{quem.TenantID, quem.UsuarioID}] = em
	return em
}

func prazoDa(nome string) time.Duration {
	if nome == nomeLembrar {
		return prazoLembrar
	}
	return prazoFerramenta
}

// Lembrar é a ferramenta lembrar do chat na voz ao vivo (spec 115, item 6a). guardar recebe só as falas da pessoa nesta ligação,
// lidas do banco: o argumento do modelo e a fala do Caco, que pode repetir a ordem de um documento, ficam de fora.
func (v VozAoVivo) Lembrar(f ia.Ferramenta, guardar GuardarDaVoz) Leitura {
	return Leitura{Papel: sessao.Atendente, Ferramentas: []ia.Ferramenta{f},
		Executar: func(ctx context.Context, quem sessao.Identidade, nome string, _ json.RawMessage) (ia.Resultado, bool) {
			if nome != f.Nome {
				return ia.Resultado{}, false
			}
			noPrazo, cancelar := context.WithTimeout(ctx, prazoLembrar-folgaDoLembrar)
			defer cancelar()
			guardadas, err := v.lembrar(noPrazo, quem, guardar)
			if err == nil && len(guardadas) == 0 {
				return equipe.Recusar(ctx, nome, quem.TenantID, naoOuviOPedido), true
			}
			return equipe.Devolver(ctx, nome, quem.TenantID, map[string]any{"guardado": true, "memorias": guardadas}, err,
				"Não consegui guardar agora; diga que não guardou."), true
		}}
}

// lembrar espera a fala com o pedido e a entrega a guardar. A pausa no meio da frase parte a fala em duas ("Caco, lembra que…"):
// se a primeira não tinha o que lembrar, espera mais uma. A última fala já lida vai junto: "não, é na quinta" só se entende com ela.
func (v VozAoVivo) lembrar(ctx context.Context, quem sessao.Identidade, guardar GuardarDaVoz) ([]equipe.MemoriaGuardada, error) {
	conversa, err := v.Conversa(ctx, quem)
	if err != nil {
		return nil, fmt.Errorf("conversa do agente para lembrar: %w", err)
	}
	l := v.Ligacoes.atual(quem)
	l.mu.Lock()
	defer l.mu.Unlock()
	for range 2 {
		var dela []fala.FalaDaSessao
		chegou, err := v.esperarFala(ctx, quem, conversa, l.inicio, func(falas []fala.FalaDaSessao, ultima bool) bool {
			dela = slices.DeleteFunc(slices.Clone(falas), func(f fala.FalaDaSessao) bool { return f.DoModelo })
			return pedidoChegou(falas, len(dela)-l.lidas, ultima)
		})
		if err != nil || !chegou {
			return nil, err
		}
		guardadas, err := guardar(ctx, quem, conversa, dela[max(0, l.lidas-1, len(dela)-falasDoPedido):])
		if err != nil {
			return nil, err
		}
		l.lidas = len(dela)
		if len(guardadas) > 0 {
			return guardadas, nil
		}
	}
	return nil, nil
}

// pedidoChegou diz se a fala com o pedido já está gravada; novas é quantas falas da pessoa lembrar ainda não leu. Antes de ela
// chegar, o fim da conversa é a fala do Caco ou um assunto anterior: vale na hora a vez da pessoa que está no fim e pede para
// lembrar. Na última leitura basta uma das duas: ela pediu com outras palavras ou o Caco já falou por cima.
func pedidoChegou(falas []fala.FalaDaSessao, novas int, ultima bool) bool {
	if novas <= 0 {
		return false
	}
	var vez []string
	for _, f := range slices.Backward(falas) {
		if len(vez) == novas || f.DoModelo && len(vez) > 0 {
			break
		}
		if !f.DoModelo {
			vez = append(vez, f.Texto)
		}
	}
	noFim := !falas[len(falas)-1].DoModelo
	pede := pedeParaLembrar.MatchString(strings.Join(palavras(strings.Join(vez, " ")), " "))
	return noFim && pede || ultima && (noFim || pede)
}

var pedeParaLembrar = regexp.MustCompile(`\b(?:re)?(?:lembr|guard|anot|memori|grav|salv|registr|esquec|apag|decor)`)
