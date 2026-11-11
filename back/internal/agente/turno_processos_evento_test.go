package agente

import (
	"bufio"
	"bytes"
	"encoding/json"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// logDoTeste guarda o log JSON do teste; o handler escreve de goroutines do River.
type logDoTeste struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *logDoTeste) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *logDoTeste) texto() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// capturarConsultas troca o log padrão até o fim do teste e devolve os resultados do processo.consultado.v1, conferindo
// que nenhuma linha do evento leva CPF ou número do processo.
func capturarConsultas(t *testing.T) func() []string {
	t.Helper()
	log := &logDoTeste{}
	antigo := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(log, nil)))
	t.Cleanup(func() { slog.SetDefault(antigo) })
	return func() []string {
		var resultados []string
		linhas := bufio.NewScanner(strings.NewReader(log.texto()))
		for linhas.Scan() {
			var e struct {
				Msg       string `json:"msg"`
				Resultado string `json:"resultado"`
			}
			if json.Unmarshal(linhas.Bytes(), &e) != nil || e.Msg != processo.EventoConsultado {
				continue
			}
			for _, proibido := range []string{"52998224725", "529.982", cnjDoCliente} {
				if strings.Contains(linhas.Text(), proibido) {
					t.Errorf("o evento leva %q: %s", proibido, linhas.Text())
				}
			}
			resultados = append(resultados, e.Resultado)
		}
		return resultados
	}
}

// "Valor e medição" da spec 026: cada consulta emite o resultado; pedir o CPF, o andamento e o segredo também.
func TestTurno_ConsultaEmiteResultado(t *testing.T) {
	casos := map[string]struct {
		segredo bool
		quero   []string
	}{
		"andamento": {false, []string{processo.ResultadoCPFPedido, processo.ResultadoAndamento}},
		"segredo":   {true, []string{processo.ResultadoCPFPedido, processo.ResultadoSegredo}},
	}
	for nome, caso := range casos {
		t.Run(nome, func(t *testing.T) {
			eventos := capturarConsultas(t)
			c := novoCenario(t, iateste.Chamadas(chamarConsulta("1")), iateste.Chamadas(chamarCPF("2", cpfDoCliente)),
				iateste.Chamadas(chamarConsulta("3")), iateste.Chamadas(enviarTexto("4", "Saiu um despacho.")), iateste.Texto(""))
			k := c.comChaveCPF(t)
			conv := c.receber(t, "5511900260008", "como está meu processo?")
			cliente := c.contatoDa(t, conv)
			if _, err := contato.DefinirCPF(t.Context(), c.pool, k, c.tenant, cliente, cpfDoCliente); err != nil {
				t.Fatal(err)
			}
			c.processo(t, cliente, cnjDoCliente, caso.segredo)
			if err := c.rodar(t, conv, 1); err != nil {
				t.Fatal(err)
			}
			if got := eventos(); !slices.Equal(got, caso.quero) {
				t.Errorf("eventos = %q, quero %q", got, caso.quero)
			}
			if n := testebanco.Eventos(t, c.pool, c.tenant, processo.EventoConsultado); n != len(caso.quero) {
				t.Errorf("%s no barramento = %d, quero %d", processo.EventoConsultado, n, len(caso.quero))
			}
			if n := testebanco.Eventos(t, c.pool, c.tenant, conversa.EventoCPFConfirmado); n != 1 {
				t.Errorf("%s no barramento = %d, quero 1", conversa.EventoCPFConfirmado, n)
			}
		})
	}
}
