package agente

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river/rivertype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

// Spec 018, cenários 1-13, 20 e 25: o turno do Atendimento contra o Postgres, com o falso da IA e da Meta.

func TestTurno_AgrupaRajadaERespondeUmaVez(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Bom dia! Como posso ajudar?")), iateste.Texto(""))
	conv := c.receber(t, "5511900000001", "oi")
	c.receber(t, "5511900000001", "tudo bem?")
	c.receber(t, "5511900000001", "preciso de ajuda")
	if n := c.jobs(t, "agente.turno", conv); n != 1 {
		t.Fatalf("jobs do turno = %d, quero 1 para a rajada", n)
	}
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"Bom dia! Como posso ajudar?"}) {
		t.Errorf("enviados = %q", got)
	}
	primeiro := c.modelo.Pedidos()[0]
	if m := primeiro.Mensagens; len(m) != 1 || m[0].Texto != "oi\ntudo bem?\npreciso de ajuda" {
		t.Errorf("histórico = %+v, quero a rajada numa vez do cliente", m)
	}
	if !strings.Contains(primeiro.Volatil, "horário de Brasília") || !strings.HasPrefix(primeiro.Estavel, InstrucoesPlataforma) {
		t.Errorf("prompt sem as camadas: estável %.40q, volátil %q", primeiro.Estavel, primeiro.Volatil)
	}
	if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoRespondeu {
		t.Errorf("registro = %+v", r)
	}
	if n := c.jobs(t, "agente.fechamento", conv); n != 1 {
		t.Errorf("fechamento enfileirado %d vezes, quero 1", n)
	}
}

// Duas entradas ao mesmo tempo criam dois jobs; a trava põe um na espera e ele para em "já respondida".
func TestTurno_DoisJobsUmaResposta(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
	conv := c.receber(t, "5511900000002", "oi")
	erros := make([]error, 2)
	var wg sync.WaitGroup
	for i := range erros {
		wg.Go(func() { erros[i] = c.rodar(t, conv, 1) })
	}
	wg.Wait()
	for _, err := range erros {
		var soneca *rivertype.JobSnoozeError
		if err != nil && !errors.As(err, &soneca) {
			t.Fatal(err)
		}
	}
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); len(got) != 1 {
		t.Errorf("enviados = %q, quero uma resposta só", got)
	}
	if n := len(c.modelo.Pedidos()); n != 2 {
		t.Errorf("chamadas ao modelo = %d, quero 2 (o segundo turno não chama)", n)
	}
}

func TestTurno_FiltroSemModelo(t *testing.T) {
	casos := map[string]func(c *cenario){
		"agente desligado": func(c *cenario) {
			c.exec(t, `UPDATE agentes SET ligado = false WHERE tenant_id = $1`, c.tenant)
		},
		"canal desconectado": func(c *cenario) {
			c.exec(t, `UPDATE canais_whatsapp SET caiu_em = now() WHERE id = $1`, c.numero)
		},
		"conversa com humano": func(c *cenario) {
			c.exec(t, `UPDATE conversas SET atendimento = 'aguardando_humano', aguardando_desde = now() WHERE tenant_id = $1`, c.tenant)
		}, "contato bloqueado": func(c *cenario) {
			c.emTx(t, func(tx pgx.Tx) error {
				var contatoID pgtype.UUID
				if err := tx.QueryRow(t.Context(), `SELECT contato_id FROM conversas WHERE tenant_id = $1`, c.tenant).Scan(&contatoID); err != nil {
					return err
				}
				return contato.Bloquear(t.Context(), tx, c.tenant, contatoID, pgtype.UUID{})
			})
		},
	}
	for nome, preparar := range casos {
		t.Run(nome, func(t *testing.T) {
			c := novoCenario(t)
			conv := c.receber(t, "5511900000003", "oi")
			preparar(c)
			if err := c.rodar(t, conv, 1); err != nil {
				t.Fatal(err)
			}
			if len(c.modelo.Pedidos()) != 0 || len(c.meta.enviados()) != 0 {
				t.Errorf("filtro chamou o modelo (%d) ou enviou (%q)", len(c.modelo.Pedidos()), c.meta.enviados())
			}
		})
	}
}

// O isolamento: o job com o tenant de outro escritório não toca a conversa.
func TestTurno_OutroEscritorioNaoResponde(t *testing.T) {
	a, b := novoCenario(t), novoCenario(t)
	conv := a.receber(t, "5511900000004", "oi")
	b.turno = NewTurno(Dependencias{Pool: b.pool, Modelo: b.modelo, Conversas: a.turno.Conversas})
	if err := b.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if len(b.modelo.Pedidos()) != 0 || len(a.meta.enviados()) != 0 || len(a.turnos(t, conv)) != 0 {
		t.Error("o turno de B mexeu na conversa de A")
	}
}

func TestTurno_MudoPedeUmaCorrecao(t *testing.T) {
	c := novoCenario(t, iateste.Texto("Olá, tudo bem?"), iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Texto(""))
	conv := c.receber(t, "5511900000005", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"Olá!"}) {
		t.Errorf("enviados = %q", got)
	}
	m := c.modelo.Pedidos()[1].Mensagens
	if m[len(m)-1].Texto != correcaoMudo {
		t.Errorf("segunda chamada sem a correção: %+v", m[len(m)-1])
	}
}

func TestTurno_MudoDuasVezesPassa(t *testing.T) {
	c := novoCenario(t, iateste.Texto("hum"), iateste.Texto("hum"))
	conv := c.receber(t, "5511900000006", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != fimMudo.texto {
		t.Errorf("atendimento = %s (%s), quero passada", at, motivo)
	}
	if len(c.meta.enviados()) != 1 {
		t.Errorf("enviados = %q, quero só o aviso da passagem", c.meta.enviados())
	}
}

func TestTurno_AteTresMensagens(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "um"), enviarTexto("2", "dois"), enviarTexto("3", "três"), enviarTexto("4", "quatro")))
	conv := c.receber(t, "5511900000007", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"um", "dois", "três"}) {
		t.Errorf("enviados = %q, quero só 3", got)
	}
}

// Ordem obrigatória: o aviso sai com a conversa ainda na IA (o envio do agente recusa fora dela), depois passa.
func TestTurno_PedidoDePessoaAvisaEPassaSemModelo(t *testing.T) {
	c := novoCenario(t)
	conv := c.receber(t, "5511900000008", "bom dia")
	c.receber(t, "5511900000008", "quero falar com o advogado")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if len(c.modelo.Pedidos()) != 0 {
		t.Error("pedido de pessoa chamou o modelo")
	}
	if len(c.meta.enviados()) != 1 {
		t.Errorf("enviados = %q, quero o aviso", c.meta.enviados())
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != MotivoPediuPessoa {
		t.Errorf("atendimento = %s (%s)", at, motivo)
	}
	if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoPassou {
		t.Errorf("registro = %+v", r)
	}
}

func TestTurno_MesmoVetoTresVezesPassa(t *testing.T) {
	promessa := enviarTexto("1", "Fique tranquilo, vamos ganhar a causa.")
	c := novoCenario(t, iateste.Chamadas(promessa), iateste.Chamadas(promessa), iateste.Chamadas(promessa))
	c.turno.vetos = NewVetos(classificador{`{"promessaJuridica": true, "negaSerAutomatico": false}`})
	conv := c.receber(t, "5511900000009", "vou ganhar o processo?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); len(got) != 1 || strings.Contains(got[0], "ganhar") {
		t.Errorf("enviados = %q, quero só o aviso", got)
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != motivosDoVeto[VetoPromessa] {
		t.Errorf("atendimento = %s (%s)", at, motivo)
	}
	if r := c.turnos(t, conv); len(r) != 1 || strings.Count(r[0].vetos, VetoPromessa) != 3 {
		t.Errorf("registro = %+v, quero os 3 vetos", r)
	}
}

func TestTurno_ChaveRecusadaCancelaEPassa(t *testing.T) {
	c := novoCenario(t, iateste.Falha(ia.ErrChaveRecusada))
	conv := c.receber(t, "5511900000010", "oi")
	err := c.rodar(t, conv, 1)
	var cancelado *rivertype.JobCancelError
	if !errors.As(err, &cancelado) {
		t.Fatalf("erro = %v, quero o job cancelado", err)
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != fimChaveRecusou.texto {
		t.Errorf("atendimento = %s (%s)", at, motivo)
	}
	var critico int
	if err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND tipo = 'agente_falhou'
		AND gravidade = 'critico' AND ref_id = $2`, c.tenant, conv).Scan(&critico); err != nil || critico != 1 {
		t.Errorf("aviso crítico = %d, %v", critico, err)
	}
	if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoFalhou {
		t.Errorf("registro = %+v", r)
	}
}

// Falha da IA depois de um envio: o retry retoma o turno aberto e não manda de novo (cenário 11).
func TestTurno_RetryNaoDuplicaEnvio(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")), iateste.Falha(ia.ErrIndisponivel))
	conv := c.receber(t, "5511900000011", "oi")
	if err := c.rodar(t, conv, 1); !errors.Is(err, ia.ErrIndisponivel) {
		t.Fatalf("1ª tentativa = %v, quero repetir", err)
	}
	if err := c.rodar(t, conv, 2); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"Olá!"}) {
		t.Errorf("enviados = %q, quero o Olá uma vez", got)
	}
	if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoRespondeu {
		t.Errorf("registro = %+v", r)
	}
}

// Antes da 5ª tentativa o River repete e a conversa fica com a IA; a 5ª falha avisa a Central e passa.
func TestTurno_QuintaFalhaPassa(t *testing.T) {
	c := novoCenario(t, iateste.Falha(ia.ErrIndisponivel), iateste.Falha(ia.ErrIndisponivel))
	conv := c.receber(t, "5511900000014", "oi")
	if err := c.rodar(t, conv, 1); !errors.Is(err, ia.ErrIndisponivel) {
		t.Fatalf("1ª tentativa = %v, quero repetir", err)
	}
	if at, _ := c.atendimento(t, conv); at != "ia" {
		t.Errorf("atendimento depois da 1ª falha = %s, quero ia", at)
	}
	if err := c.rodar(t, conv, tentativas); !errors.Is(err, ia.ErrIndisponivel) {
		t.Fatalf("5ª tentativa = %v", err)
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != fimFalhou.texto {
		t.Errorf("atendimento = %s (%s)", at, motivo)
	}
	if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoFalhou {
		t.Errorf("registro = %+v", r)
	}
}

// modeloComEfeito roda antes uma vez, na primeira chamada: o cliente escreve enquanto o modelo pensa.
type modeloComEfeito struct {
	ia.Modelo
	antes func()
	uma   sync.Once
}

func (m *modeloComEfeito) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	m.uma.Do(m.antes)
	return m.Modelo.Conversar(ctx, p)
}

func TestTurno_RespostaVelhaRecomeca(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "velha")), iateste.Chamadas(enviarTexto("2", "nova")), iateste.Texto(""))
	conv := c.receber(t, "5511900000012", "oi")
	c.turno.Modelo = &modeloComEfeito{Modelo: c.modelo, antes: func() { c.receber(t, "5511900000012", "é sobre o divórcio") }}
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"nova"}) {
		t.Errorf("enviados = %q, quero só a resposta à mensagem nova", got)
	}
	if r := c.turnos(t, conv); len(r) != 2 || r[0].resultado != resultadoFiltrado || r[1].resultado != resultadoRespondeu {
		t.Errorf("registro = %+v", r)
	}
}

func TestTurno_RespostaVelhaDepoisDe120sSai(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "velha")), iateste.Texto(""))
	conv := c.receber(t, "5511900000013", "oi")
	inicio, passou := time.Now(), false
	c.turno.agora = func() time.Time {
		if passou {
			return inicio.Add(tetoRespostaVelha + time.Second)
		}
		return inicio
	}
	c.turno.Modelo = &modeloComEfeito{Modelo: c.modelo, antes: func() {
		c.receber(t, "5511900000013", "alô?")
		passou = true
	}}
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"velha"}) {
		t.Errorf("enviados = %q, quero responder depois do teto", got)
	}
}

func TestChaveDoTurno_DeterministicaPorRotulo(t *testing.T) {
	turno := pgtype.UUID{Bytes: [16]byte{7}, Valid: true}
	primeira, retry, segunda := chaveDoTurno(turno, "0"), chaveDoTurno(turno, "0"), chaveDoTurno(turno, "1")
	if primeira != retry || primeira == segunda {
		t.Error("a chave precisa repetir no retry e mudar por envio")
	}
}

func TestTurno_RecusaDoModeloPassa(t *testing.T) {
	c := novoCenario(t, iateste.Falha(ia.ErrRecusado))
	conv := c.receber(t, "5511900000015", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != fimRecusou.texto {
		t.Errorf("atendimento = %s (%s)", at, motivo)
	}
}

// Cenário 1: desligado ou conversa fora da IA não gera job; a rajada com a IA gera um só.
func TestPedirTurno_SoComAtendimentoLigadoEConversaNaIA(t *testing.T) {
	c := novoCenario(t)
	c.exec(t, `UPDATE agentes SET ligado = false WHERE tenant_id = $1`, c.tenant)
	desligado := c.receber(t, "5511900000016", "oi")
	if n := c.jobs(t, "agente.turno", desligado); n != 0 {
		t.Errorf("desligado gerou %d jobs", n)
	}
	c.exec(t, `UPDATE agentes SET ligado = true WHERE tenant_id = $1`, c.tenant)
	c.exec(t, `UPDATE conversas SET atendimento = 'aguardando_humano', aguardando_desde = now() WHERE tenant_id = $1`, c.tenant)
	if n := c.jobs(t, "agente.turno", c.receber(t, "5511900000016", "alô")); n != 0 {
		t.Errorf("conversa com humano gerou %d jobs", n)
	}
}

// Fora do escopo da spec 018: áudio ainda não vira texto; passa ao humano sem chamar o modelo.
func TestTurno_AudioSemTextoPassa(t *testing.T) {
	c := novoCenario(t)
	conv := c.receber(t, "5511900000017", "oi")
	c.receberTipo(t, "5511900000017", "audio", "")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if len(c.modelo.Pedidos()) != 0 {
		t.Error("áudio foi ao modelo")
	}
	if at, motivo := c.atendimento(t, conv); at != "aguardando_humano" || motivo != fimAudio.texto {
		t.Errorf("atendimento = %s (%s)", at, motivo)
	}
}

// classificadorFora é o classificador dos vetos fora do ar.
type classificadorFora struct{}

func (classificadorFora) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	return ia.Resposta{}, ia.ErrIndisponivel
}

// Veto de risco jurídico não falha aberto: sem classificador, nada sai e o job repete.
func TestTurno_ClassificadorForaNaoEnvia(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Olá!")))
	c.turno.vetos = NewVetos(classificadorFora{})
	conv := c.receber(t, "5511900000018", "oi")
	if err := c.rodar(t, conv, 1); !errors.Is(err, ia.ErrIndisponivel) {
		t.Fatalf("erro = %v, quero repetir", err)
	}
	if len(c.meta.enviados()) != 0 {
		t.Errorf("enviou sem o classificador: %q", c.meta.enviados())
	}
}

// Só áudio passa sem modelo: reação e resposta a botão de template seguem ao modelo pelo nome.
func TestTurno_ReacaoEBotaoVaoAoModelo(t *testing.T) {
	for _, tipo := range []string{"reaction", "button"} {
		t.Run(tipo, func(t *testing.T) {
			c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Que bom!")), iateste.Texto(""))
			conv := c.receber(t, "5511900000019", "oi")
			c.receberTipo(t, "5511900000019", tipo, "")
			if err := c.rodar(t, conv, 1); err != nil {
				t.Fatal(err)
			}
			if at, _ := c.atendimento(t, conv); at != "ia" {
				t.Errorf("atendimento = %s, quero ia", at)
			}
			if got := c.meta.enviados(); !slices.Equal(got, []string{"Que bom!"}) {
				t.Errorf("enviados = %q", got)
			}
		})
	}
}
