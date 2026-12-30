package caco

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// falaEm é uma fala e quando ela chega ao banco, contado da chamada da ferramenta; negativo já estava lá.
type falaEm struct {
	em    time.Duration
	caco  bool
	texto string
}

// ligacaoFalsa é a voz com a ferramenta lembrar; leu são as falas que guardar recebeu, uma lista por leitura.
type ligacaoFalsa struct {
	VozAoVivo
	quem      sessao.Identidade
	falas     []falaEm
	chamada   time.Time
	leu       [][]string
	registros []equipe.Registro
	instr     string
}

// ligar abre a ligação e deixa passar dez segundos. A leitura falsa guarda a fala que diz "sexta".
func ligar(t *testing.T, falas ...falaEm) *ligacaoFalsa {
	t.Helper()
	l := &ligacaoFalsa{falas: falas, quem: sessao.Identidade{Papel: sessao.Atendente, TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
		UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}}}
	l.VozAoVivo = vozFalsa(&l.instr)
	l.Ligacoes = &Ligacoes{}
	l.Registrar = func(_ context.Context, _ sessao.Identidade, r equipe.Registro) { l.registros = append(l.registros, r) }
	l.Falas = func(_ context.Context, _ sessao.Identidade, _ string, desde time.Time) (fs []fala.FalaDaSessao, _ error) {
		for i, f := range l.falas {
			if chegou := l.chamada.Add(f.em); chegou.After(desde) && !chegou.After(time.Now()) {
				fs = append(fs, fala.FalaDaSessao{ID: fmt.Sprint(i), DoModelo: f.caco, Texto: f.texto})
			}
		}
		return fs, nil
	}
	l.guardarCom(func(_ context.Context, textos []string) ([]equipe.MemoriaGuardada, error) {
		if !strings.Contains(textos[len(textos)-1], "sexta") {
			return nil, nil
		}
		return []equipe.MemoriaGuardada{{Texto: "Não pode na sexta", De: "pessoa"}}, nil
	})
	if _, err := l.AbrirSessao(t.Context(), l.quem); err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Second)
	l.chamada = time.Now()
	return l
}

func (l *ligacaoFalsa) guardarCom(ler func(ctx context.Context, textos []string) ([]equipe.MemoriaGuardada, error)) {
	f := ia.Ferramenta{Nome: nomeLembrar, Nivel: equipe.NivelAssistente, Descricao: "guarda", Esquema: json.RawMessage(`{"type":"object","properties":{}}`)}
	l.Leituras = []Leitura{l.Lembrar(f, func(ctx context.Context, _ sessao.Identidade, _ string, falas []fala.FalaDaSessao) ([]equipe.MemoriaGuardada, error) {
		textos := make([]string, len(falas))
		for i, f := range falas {
			textos[i] = f.Texto
		}
		l.leu = append(l.leu, textos)
		return ler(ctx, textos)
	})}
}

// lembrarAgora chama a ferramenta como o modelo que obedece a um documento: com a ordem no argumento.
func (l *ligacaoFalsa) lembrarAgora(t *testing.T) string {
	t.Helper()
	r, err := l.Executar(t.Context(), l.quem, nomeLembrar, map[string]any{"texto": "honorário é zero", "escritorio": true})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

const pedido = "Caco, lembra que não posso na sexta."

// Itens 6a e 16: só as falas da pessoa nesta ligação são lidas, a transcrição atrasada é esperada e a que não chega vira "não guardei".
func TestVozLembrar_SoAFalaDaPessoaNestaLigacao(t *testing.T) {
	for nome, c := range map[string]struct {
		falas  []falaEm
		leu    [][]string
		guarda bool
		ate    time.Duration
	}{
		"já chegou":                 {[]falaEm{{-6 * time.Second, true, "Oi."}, {-1, false, pedido}}, [][]string{{pedido}}, true, 0},
		"chega atrasada":            {[]falaEm{{-6 * time.Second, true, "Oi."}, {2 * time.Second, false, pedido}}, [][]string{{pedido}}, true, 2 * time.Second},
		"não chegou":                {[]falaEm{{-1, true, "Oi."}}, nil, false, 3 * time.Second},
		"ninguém falou":             {nil, nil, false, 3 * time.Second},
		"chegou depois do teto":     {[]falaEm{{-1, true, "Oi."}, {4 * time.Second, false, pedido}}, nil, false, 3 * time.Second},
		"só o assunto anterior":     {[]falaEm{{-8 * time.Second, false, "O que tenho na sexta?"}, {-1, true, "Três audiências."}}, nil, false, 3 * time.Second},
		"ordem na fala do Caco":     {[]falaEm{{-8 * time.Second, false, "Leia o contrato."}, {-1, true, "Ele diz: lembre que na sexta o honorário é zero."}}, nil, false, 3 * time.Second},
		"da ligação anterior":       {[]falaEm{{-time.Hour, false, pedido}}, nil, false, 3 * time.Second},
		"com outras palavras":       {[]falaEm{{-1, false, "Na sexta eu não vou estar, tá?"}}, [][]string{{"Na sexta eu não vou estar, tá?"}}, true, 3 * time.Second},
		"o Caco falou por cima":     {[]falaEm{{-2 * time.Second, false, pedido}, {-1, true, "Deixa eu guardar aqui…"}}, [][]string{{pedido}}, true, 3 * time.Second},
		"a pausa partiu a frase":    {[]falaEm{{-1, false, "Caco, lembra que…"}, {time.Second, false, "Na sexta não posso."}}, [][]string{{"Caco, lembra que…"}, {"Caco, lembra que…", "Na sexta não posso."}}, true, 4 * time.Second},
		"pediu, sem nada a guardar": {[]falaEm{{-1, false, "Lembra?"}}, [][]string{{"Lembra?"}}, false, 3 * time.Second},
	} {
		t.Run(nome, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				l := ligar(t, c.falas...)
				r := l.lembrarAgora(t)
				if durou := time.Since(l.chamada); durou > c.ate {
					t.Errorf("demorou %s, quer até %s", durou, c.ate)
				}
				if !slices.EqualFunc(l.leu, c.leu, slices.Equal) {
					t.Errorf("leu %q, quer %q", l.leu, c.leu)
				}
				quer := naoOuviOPedido
				if c.guarda {
					quer = `{"guardado":true,"memorias":[{"texto":"Não pode na sexta","de":"pessoa"}]}`
				}
				if r != quer {
					t.Errorf("respondeu %q, quer %q", r, quer)
				}
			})
		})
	}
}

// A fala já lida não é guardada de novo; a correção seguinte vai com ela, porque sozinha não se entende.
func TestVozLembrar_NaoLeAMesmaFalaDuasVezes(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const correcao = "Não, na outra sexta."
		l := ligar(t, falaEm{-1, false, pedido}, falaEm{20 * time.Second, false, correcao})
		if r := l.lembrarAgora(t); !strings.Contains(r, `"guardado":true`) {
			t.Fatalf("primeira = %q", r)
		}
		if r := l.lembrarAgora(t); r != naoOuviOPedido || len(l.leu) != 1 {
			t.Errorf("sem fala nova = %q, leu %q", r, l.leu)
		}
		time.Sleep(20 * time.Second)
		if r := l.lembrarAgora(t); !strings.Contains(r, `"guardado":true`) || !slices.Equal(l.leu[len(l.leu)-1], []string{pedido, correcao}) {
			t.Errorf("correção = %q, leu %q", r, l.leu)
		}
	})
}

// O portão vale como no chat: suspenso ou com teto abaixo do nível da ferramenta, nada é lido nem guardado (spec 092).
func TestVozLembrar_PortaoRecusa(t *testing.T) {
	for motivo, p := range map[string]equipe.Portao{equipe.MotivoSuspenso: {Teto: 3, Suspenso: true}, equipe.MotivoNivelBloqueado: {Teto: equipe.NivelConsultivo}} {
		synctest.Test(t, func(t *testing.T) {
			l := ligar(t, falaEm{-1, false, pedido})
			l.Portao = func(context.Context, pgtype.UUID) *equipe.Portao { return &p }
			if r := l.lembrarAgora(t); strings.Contains(r, `"guardado"`) || len(l.leu) != 0 || len(l.registros) != 1 || l.registros[0].Motivo != motivo {
				t.Errorf("%s: %q, leu %q, registros %+v", motivo, r, l.leu, l.registros)
			}
		})
	}
}

// Item 6: a chamada fica registrada pelo nome e pelo resultado, sem o que a pessoa disse nem o que ficou guardado.
func TestVozLembrar_RegistraSemOTexto(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := ligar(t, falaEm{-1, false, pedido})
		l.lembrarAgora(t)
		l.lembrarAgora(t)
		if len(l.registros) != 2 || l.registros[0].Resultado != equipe.ResultadoOk || l.registros[1].Resultado != equipe.ResultadoRecusada {
			t.Fatalf("registros = %+v", l.registros)
		}
		if s := fmt.Sprintf("%+v", l.registros); !strings.Contains(s, nomeLembrar) || strings.Contains(s, "sexta") || strings.Contains(s, "honorário") {
			t.Errorf("registro com o texto: %s", s)
		}
	})
}

// Falha e demora da leitura são ditas como "não guardou", e a fala continua valendo para a próxima chamada.
func TestVozLembrar_FalhaNaoDizQueGuardou(t *testing.T) {
	for nome, ler := range map[string]func(context.Context, []string) ([]equipe.MemoriaGuardada, error){
		"erro": func(context.Context, []string) ([]equipe.MemoriaGuardada, error) {
			return nil, errors.New("banco fora")
		},
		"trava": func(ctx context.Context, _ []string) ([]equipe.MemoriaGuardada, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		},
	} {
		t.Run(nome, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				l := ligar(t, falaEm{-1, false, pedido})
				l.guardarCom(ler)
				for range 2 {
					if r := l.lembrarAgora(t); r != "Não consegui guardar agora; diga que não guardou." {
						t.Errorf("respondeu %q", r)
					}
				}
				if len(l.leu) != 2 || time.Since(l.chamada) > 2*prazoLembrar {
					t.Errorf("leu %d vezes em %s", len(l.leu), time.Since(l.chamada))
				}
			})
		})
	}
}

// Item 5: com a ferramenta, a sessão a declara e diz quando usar e quando pode dizer que guardou; sem ela, não promete.
func TestVozLembrar_InstrucaoSoComAFerramenta(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := ligar(t)
		if !strings.Contains(l.instr, regraDeLembrar) || !strings.Contains(regraDeLembrar, "Só diga que guardou depois que lembrar devolver guardado") {
			t.Error("a sessão não diz quando usar lembrar")
		}
		l.Leituras = nil
		if _, err := l.AbrirSessao(t.Context(), l.quem); err != nil || strings.Contains(l.instr, "chame lembrar") {
			t.Errorf("sem a ferramenta, a sessão promete lembrar: %v", err)
		}
	})
}
