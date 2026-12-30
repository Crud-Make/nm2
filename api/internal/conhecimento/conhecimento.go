package conhecimento

import (
	"context"
	"errors"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// Busca fixa da 1ª versão (spec 022, cenário 14 e "Fora do escopo").
const (
	Limiar         = 0.40
	limitePadrao   = 5
	limiteMaximo   = 10
	perguntaMaxima = 1000
)

// Estados da fonte (schema FonteConhecimento do contrato).
const (
	estadoIndexando     = "indexando"
	estadoPronta        = "pronta"
	estadoSemTexto      = "sem_texto"
	estadoSemCredencial = "sem_credencial" //nolint:gosec // nome de estado, não credencial
	estadoFalhou        = "falhou"
	estadoArquivada     = "arquivada"
)

// Tipos de fonte.
const (
	tipoFAQ       = "faq"
	tipoDocumento = "documento"
)

// ErrSemChave é a OPENAI_API_KEY ausente ou recusada: a busca roda só por palavra e, sem trecho, volta este erro (503 na
// rota; orientação no turno do agente).
var ErrSemChave = errors.New("conhecimento: sem chave de embedding")

// Embedder é a fronteira com o provedor de embedding (decisão 012); o falso dos testes entra aqui.
type Embedder interface {
	Embedar(ctx context.Context, textos []string) (embedding.Resultado, error)
}

// Trecho é o mesmo do turno do agente (texto, nota e nome da fonte, nunca id interno; cenário 15) e o do contrato.
type Trecho = agente.Trecho

// Resultado da busca: os trechos acima do limiar e a melhor nota mesmo abaixo dele (nil sem candidato).
type Resultado struct {
	Itens      []Trecho
	Limiar     float64
	MelhorNota *float64
	// SoPorPalavra: o provedor de embedding falhou e só a busca por palavra rodou; notas 0 e sem MelhorNota (cenário 20).
	SoPorPalavra bool
}

// Servico é a porta pública do módulo: rotas, job de indexação e a busca do agente.
type Servico struct {
	pool     *pgxpool.Pool
	embedder Embedder
	arquivos *disco
	fila     *river.Client[pgx.Tx]
	midia    LeitorDeMidia
	gasto    func(ctx context.Context, tenant pgtype.UUID, centavos float64)
	nomes    chat.Nomes    // de quem sugeriu e de quem decidiu (spec 112)
	esquecer esquecedor    // nil, a memória das avaliações fica como está
	prazoPDF time.Duration // o teste encurta para provar o cenário 6 sem esperar 60 s
}

// acimaDoLimiar aplica o limiar no código: o banco devolve o top-k sem corte para a melhor nota medir o que faltou.
func acimaDoLimiar(candidatos []Trecho, limite int) Resultado {
	r := Resultado{Limiar: Limiar, Itens: []Trecho{}}
	if len(candidatos) > 0 {
		melhor := candidatos[0].Nota
		r.MelhorNota = &melhor
	}
	for _, c := range candidatos {
		if c.Nota >= Limiar && len(r.Itens) < limite {
			r.Itens = append(r.Itens, c)
		}
	}
	return r
}

// New recebe o pool, o provedor de embedding e o MIDIA_DIR, onde fica o arquivo enviado (decisão 008).
func New(pool *pgxpool.Pool, e Embedder, midiaDir string) (*Servico, error) {
	d, err := abrirDisco(midiaDir)
	if err != nil {
		return nil, err
	}
	return &Servico{pool: pool, embedder: e, arquivos: d, prazoPDF: prazoPDF}, nil
}

// LigarGasto entrega a soma do gasto de IA do mês (spec 023) para o custo do embedding.
func (s *Servico) LigarGasto(g func(ctx context.Context, tenant pgtype.UUID, centavos float64)) {
	s.gasto = g
}

// gastarEmbedding soma os tokens cobrados pelo provedor de embedding.
// shortcut: o pedido em dobro da busca (embedding.enviarEmDobro) pode cobrar duas vezes e soma uma; custo de centésimos.
func (s *Servico) gastarEmbedding(ctx context.Context, tenant pgtype.UUID, tokens int) {
	if s.gasto != nil && tokens > 0 {
		s.gasto(ctx, tenant, float64(tokens)*embedding.CentavosPorToken)
	}
}

// LigarNomes entrega os nomes da equipe (módulo usuario) para a fila das propostas e o recado a quem sugeriu.
func (s *Servico) LigarNomes(n chat.Nomes) { s.nomes = n }

// esquecedor tira da memória do Caco, na transação que mudou a FAQ, a resposta certa das avaliações destas mensagens.
type esquecedor func(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, mensagens []pgtype.UUID) error

// LigarMemoria entrega o esquecimento da memória do Caco (módulo orquestrador): a regra que sai da FAQ não pode continuar chegando por lá
// (spec 116, item 28).
func (s *Servico) LigarMemoria(e esquecedor) { s.esquecer = e }

// LigarFila entrega o cliente do River depois de criado: a fila precisa do worker, e o worker do Servico.
func (s *Servico) LigarFila(fila *river.Client[pgx.Tx]) { s.fila = fila }

// rrfK é a constante do Reciprocal Rank Fusion: posição 1 vale 1/61, posição 10 vale 1/70.
const rrfK = 60

// hibrido junta a busca por significado (cortada no limiar) e a por palavra (achou o termo, entra mesmo com nota
// baixa: nome próprio, número de processo) pelo RRF; o mesmo conteúdo (chaveDeConteudo) nas duas soma e volta uma vez.
// A melhor nota segue sendo a do cosseno.
func hibrido(porSentido, porPalavra []Trecho, limite int) Resultado {
	r := acimaDoLimiar(semRepetir(porSentido), limite)
	pontos := map[string]float64{}
	itens := map[string]Trecho{}
	somar := func(ts []Trecho) {
		for i, t := range ts {
			k := chaveDeConteudo(tarefaDoTrecho(t.Conteudo), t.Conteudo)
			pontos[k] += 1.0 / float64(rrfK+i+1)
			itens[k] = t
		}
	}
	somar(r.Itens)
	somar(semRepetir(porPalavra))
	ordem := make([]string, 0, len(itens))
	for c := range itens {
		ordem = append(ordem, c)
	}
	sort.Slice(ordem, func(i, j int) bool { // empate: maior cosseno, depois o texto, para a ordem não variar
		a, b := ordem[i], ordem[j]
		if pontos[a] != pontos[b] {
			return pontos[a] > pontos[b]
		}
		if itens[a].Nota != itens[b].Nota {
			return itens[a].Nota > itens[b].Nota
		}
		return a < b
	})
	r.Itens = r.Itens[:0:0]
	for _, c := range ordem[:min(len(ordem), limite)] {
		r.Itens = append(r.Itens, itens[c])
	}
	return r
}
