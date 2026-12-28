package busca

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Limites da investigação (ia-busca/index.ts:43 e :146).
const (
	maxParaIA     = 30
	maxHistorico  = 3
	maxAchados    = 6
	maxSugestoes  = 3
	prazoIA       = 30 * time.Second
	maxRespAntiga = 500
)

// Motivos da falha, os mesmos da IA Jurídica (contrato, 503).
const (
	MotivoSemChave   = "sem_chave"
	MotivoSemCredito = "sem_credito"
)

// ErrPerguntaCurta vira 422 sem chamar a IA (ia-busca/index.ts:137).
var ErrPerguntaCurta = errors.New("busca: pergunta curta")

// ErroIA carrega o motivo que a tela traduz; a busca por texto continua de pé.
type ErroIA struct{ Motivo string }

func (e *ErroIA) Error() string { return "busca: ia: " + e.Motivo }

// Teto é o teto mensal da IA (spec 023), entregue pelo main para o módulo não importar o agente.
type Teto struct {
	Estourado func(ctx context.Context, tenant pgtype.UUID) bool
	Somar     func(ctx context.Context, tenant pgtype.UUID, centavos float64)
}

// Investigador é a pesquisa com IA: termos, busca, parecer.
type Investigador struct {
	Busca    *Busca
	Modelo   ia.Modelo
	TemChave func(ctx context.Context) bool
	Teto     Teto
	// procurar é a busca do banco; os testes trocam.
	procurar func(ctx context.Context, quem sessao.Identidade, termos []string, porTipo int) ([]Resultado, error)
}

// Anterior é uma pergunta já respondida da mesma investigação.
type Anterior struct {
	Pergunta string `json:"pergunta"`
	Resposta string `json:"resposta"`
}

// Investigacao é a resposta da IA com os resultados; os achados sobem na ordem que a IA apontou.
type Investigacao struct {
	Termos       []string    `json:"termos"`
	Resposta     string      `json:"resposta"`
	NaoEncontrei *string     `json:"naoEncontrei"`
	BuscarTambem []string    `json:"buscarTambem"`
	Resultados   []Resultado `json:"resultados"`
}

// Investigar segue ia-busca/index.ts:135-316, sem as mensagens em volta (fora de escopo na spec).
func (s *Investigador) Investigar(ctx context.Context, quem sessao.Identidade, pergunta string, h []Anterior) (Investigacao, error) {
	tenant := quem.TenantID
	texto := strings.TrimSpace(pergunta)
	if len([]rune(texto)) < minQuery {
		return Investigacao{}, ErrPerguntaCurta
	}
	if s.Modelo == nil || !s.TemChave(ctx) {
		return Investigacao{}, &ErroIA{Motivo: MotivoSemChave}
	}
	if s.Teto.Estourado(ctx, tenant) {
		return Investigacao{}, &ErroIA{Motivo: MotivoSemCredito}
	}
	if len(h) > maxHistorico {
		h = h[len(h)-maxHistorico:]
	}
	antes := conversaAnterior(h)
	termos := s.termos(ctx, tenant, antes, texto)
	procurar := s.procurar
	if procurar == nil {
		procurar = s.Busca.procurar
	}
	achados, err := procurar(ctx, quem, termos, porTipoIA)
	if err != nil {
		return Investigacao{}, err
	}
	inv := Investigacao{Termos: termos, BuscarTambem: []string{}, Resultados: achados}
	if len(achados) == 0 {
		nada := "Nenhum texto da plataforma tem esses termos."
		inv.Resposta, inv.NaoEncontrei = "Não encontrei nada com "+aspas(termos)+".", &nada
		return inv, nil
	}
	s.parecer(ctx, tenant, antes, texto, &inv)
	return inv, nil
}

// termos pede à IA os termos; se ela falhar, vão as próprias palavras (ia-busca/index.ts:164-167).
func (s *Investigador) termos(ctx context.Context, tenant pgtype.UUID, antes, texto string) []string {
	var r struct {
		Termos []string `json:"termos"`
	}
	if s.perguntar(ctx, tenant, instrucaoTermos, antes+"PEDIDO ATUAL: "+cortar(texto, maxQuery), 200, &r) {
		var limpos []string
		for _, t := range r.Termos {
			if t = strings.TrimSpace(t); len([]rune(t)) >= 2 {
				limpos = append(limpos, t)
			}
		}
		if len(limpos) > 0 {
			return limitar(limpos)
		}
	}
	return termosDaBusca(texto)
}

// perguntar chama o modelo rápido, soma o custo no tenant e lê o JSON; false é falha ou JSON torto.
func (s *Investigador) perguntar(ctx context.Context, tenant pgtype.UUID, instrucao, conteudo string, maxTokens int, destino any) bool {
	ctxIA, cancelar := context.WithTimeout(ctx, prazoIA)
	defer cancelar()
	r, err := s.Modelo.Conversar(ctxIA, ia.Pedido{
		Modelo: ia.ModeloRapido, Estavel: instrucao, MaxTokens: maxTokens,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: conteudo}},
	})
	s.Teto.Somar(context.WithoutCancel(ctx), tenant, r.Uso.CustoCentavos)
	slog.InfoContext(ctx, "busca: ia", "tenant_id", tenant.String(), "entrada", r.Uso.Entrada, "saida", r.Uso.Saida,
		"custo_centavos", r.Uso.CustoCentavos, "ok", err == nil)
	if err != nil {
		return false
	}
	return json.Unmarshal([]byte(semCerca(r.Texto)), destino) == nil
}

func conversaAnterior(h []Anterior) string {
	var b strings.Builder
	for _, a := range h {
		b.WriteString("PERGUNTA ANTERIOR: " + a.Pergunta + "\nRESPOSTA ANTERIOR: " + cortar(a.Resposta, maxRespAntiga) + "\n\n")
	}
	return b.String()
}

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func aspas(termos []string) string {
	q := make([]string, len(termos))
	for i, t := range termos {
		q[i] = `"` + t + `"`
	}
	return strings.Join(q, ", ")
}

// semCerca tira o ```json que o modelo às vezes põe em volta.
func semCerca(t string) string {
	t = strings.TrimSpace(t)
	t = strings.TrimPrefix(strings.TrimPrefix(t, "```json"), "```")
	return strings.TrimSpace(strings.TrimSuffix(t, "```"))
}
