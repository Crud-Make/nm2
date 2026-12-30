package conhecimento

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// prazoReformulacao é quanto a busca das reformulações pode levar depois que elas chegam (spec 104, item 8).
const prazoReformulacao = 3 * time.Second

// Reformulacao entrega à busca, que já começou pela pergunta como a pessoa escreveu, os outros jeitos de dizê-la que o
// classificador escreve depois (spec 104).
type Reformulacao struct {
	chegou     chan struct{}
	continuada bool // há conversa antes: a pergunta pode depender dela
	textos     []string
	completa   string
	tema       string
	quando     time.Time
	espera     time.Duration // só a goroutine da busca lê e grava
}

type chaveReformulacao struct{}

// ComReformulacao marca a busca que espera reformulações. Quem chama tem de chamar Entregar uma vez, mesmo sem texto, ou
// cancelar o ctx.
func ComReformulacao(ctx context.Context, continuada bool) (context.Context, *Reformulacao) {
	r := &Reformulacao{chegou: make(chan struct{}), continuada: continuada}
	return context.WithValue(ctx, chaveReformulacao{}, r), r
}

// Entregar solta a busca com os textos; completa é a pergunta por inteiro quando ela depende da conversa, e tema, o assunto
// público dela; vazios quando não há.
func (r *Reformulacao) Entregar(completa, tema string, textos []string) {
	r.completa, r.tema, r.textos, r.quando = completa, tema, textos, time.Now()
	close(r.chegou)
}

func (r *Reformulacao) esperar(ctx context.Context) []string {
	inicio := time.Now()
	defer func() { r.espera = time.Since(inicio) }()
	select {
	case <-r.chegou:
		return r.textos
	case <-ctx.Done():
		return nil
	}
}

func reformulacaoDe(ctx context.Context) *Reformulacao {
	r, _ := ctx.Value(chaveReformulacao{}).(*Reformulacao)
	return r
}

// PerguntaCompleta é a pergunta para a fonte externa (lei, jurisprudência), que é consultada uma vez só: havendo conversa
// antes, espera o classificador dizer se ela depende dela; senão, volta na hora como veio.
func PerguntaCompleta(ctx context.Context, pergunta string) string {
	r := reformulacaoDe(ctx)
	if r == nil || !r.continuada {
		return pergunta
	}
	select {
	case <-r.chegou:
		return cmp.Or(r.completa, pergunta)
	case <-ctx.Done():
		return pergunta
	}
}

// TemaDaPergunta espera o assunto público que o classificador tirou da pergunta, ainda sem a limpeza; vazio quando não há.
func TemaDaPergunta(ctx context.Context) string {
	r := reformulacaoDe(ctx)
	if r == nil {
		return ""
	}
	select {
	case <-r.chegou:
		return r.tema
	case <-ctx.Done():
		return ""
	}
}

// MedidaDaReformulacao diz, depois da busca, quantas reformulações ela recebeu e quanto ficou parada esperando por elas.
func MedidaDaReformulacao(ctx context.Context) (quantas int, espera time.Duration) {
	r := reformulacaoDe(ctx)
	if r == nil || r.espera == 0 {
		return 0, 0
	}
	return len(r.prontas()), r.espera
}

// prontas são as reformulações que já chegaram, sem esperar por elas.
func (r *Reformulacao) prontas() []string {
	if r == nil {
		return nil
	}
	select {
	case <-r.chegou:
		return r.textos
	default:
		return nil
	}
}

// ampliarReformulada amplia os acertos da pergunta e, chegando reformulações, os junta aos delas e amplia de novo.
// Reformulação com erro ou fora do prazo não muda nada; busca por ID ou só por palavra (sem vetor) não as usa.
func (s *Servico) ampliarReformulada(ctx context.Context, b *busca, res Resultado, teto int) (acertos, inteiro Resultado) {
	inteiro = s.ampliar(ctx, b, res, teto)
	r := reformulacaoDe(ctx)
	if r == nil || b.vetor == "" {
		return res, inteiro
	}
	textos := r.esperar(ctx)
	if len(textos) == 0 {
		return res, inteiro
	}
	ctxR, cancelar := context.WithDeadline(ctx, r.quando.Add(prazoReformulacao))
	defer cancelar()
	junto, err := s.buscarReformulacoes(ctxR, b, res, textos)
	if err == nil {
		ampliado := s.ampliar(ctxR, b, junto, teto)
		if err = ctxR.Err(); err == nil {
			return junto, comNotaDoAcerto(ampliado, junto.Itens)
		}
	}
	slog.WarnContext(ctx, "conhecimento: reformulações", "tenant_id", b.tenant.String(), "quantas", len(textos), "erro", err)
	return res, inteiro
}

// buscarReformulacoes busca cada texto com os mesmos filtros da pergunta, um embedding para todos e uma conexão por texto
// (o classificador manda até 2), e junta tudo aos acertos dela.
func (s *Servico) buscarReformulacoes(ctx context.Context, b *busca, res Resultado, textos []string) (Resultado, error) {
	r, err := s.embedder.Embedar(ctx, textos)
	if err != nil {
		return Resultado{}, fmt.Errorf("embedar reformulações: %w", err)
	}
	s.gastarEmbedding(ctx, b.tenant, r.Tokens)
	buscas, achados, erros := make([]busca, len(textos)), make([]Resultado, len(textos)), make([]error, len(textos))
	var wg sync.WaitGroup
	for i, texto := range textos {
		buscas[i] = busca{tenant: b.tenant, agente: b.agente, cliente: b.cliente, direcao: b.direcao, areas: b.areas, travados: b.travados, soCanal: b.soCanal,
			fontes: b.fontes, limite: b.limite, pergunta: texto, vetor: vetorTexto(r.Vetores[i]), fonteDe: map[string]pgtype.UUID{}}
		if b.fontes == nil { // o ID não vale na busca institucional
			buscas[i].ids = IDsDoClickUp(texto)
		}
		wg.Go(func() { achados[i], erros[i] = s.buscarComVetor(ctx, &buscas[i]) })
	}
	wg.Wait()
	if err := errors.Join(erros...); err != nil {
		return Resultado{}, err
	}
	listas := make([][]Trecho, len(textos))
	for i, a := range achados {
		listas[i] = a.Itens
		maps.Copy(b.fonteDe, buscas[i].fonteDe)
		b.porPalavra = slices.Concat(b.porPalavra, buscas[i].porSentido, buscas[i].porPalavra) // a comSituacao procura a oficial aqui
		if a.MelhorNota != nil && (res.MelhorNota == nil || *a.MelhorNota > *res.MelhorNota) {
			res.MelhorNota = a.MelhorNota
		}
	}
	res.Itens = juntar(res.Itens, listas, b.limite)
	return res, nil
}

// buscarComVetor é a busca de um texto já embedado: pelo ID, se ele cita tarefa que existe, ou a híbrida.
func (s *Servico) buscarComVetor(ctx context.Context, b *busca) (Resultado, error) {
	res, err := s.buscarPorID(ctx, b)
	if err != nil || len(res.Itens) > 0 {
		return res, err
	}
	return s.juntarBuscas(ctx, b)
}

func chaveDo(t Trecho) string { return chaveDeConteudo(tarefaDoTrecho(t.Conteudo), t.Conteudo) }

// juntar ordena por RRF os acertos da pergunta e os das reformulações, até limite. No empate a pergunta vem antes, e a
// primeira metade dela sempre fica (spec 104, item 5). Trecho repetido entra uma vez, com a maior nota.
func juntar(daPergunta []Trecho, outras [][]Trecho, limite int) []Trecho {
	pontos, notas, garantidos := map[string]float64{}, map[string]float64{}, map[string]bool{}
	var todos []Trecho
	for n, lista := range append([][]Trecho{daPergunta}, outras...) {
		for i, t := range lista {
			k := chaveDo(t)
			if n == 0 && i < limite/2 {
				garantidos[k] = true
			}
			if _, visto := pontos[k]; !visto {
				todos = append(todos, t)
			}
			pontos[k] += 1.0 / float64(rrfK+i+1)
			notas[k] = max(notas[k], t.Nota)
		}
	}
	slices.SortStableFunc(todos, func(a, b Trecho) int { return cmp.Compare(pontos[chaveDo(b)], pontos[chaveDo(a)]) })
	saida, vagas := make([]Trecho, 0, limite), limite-len(garantidos)
	for _, t := range todos {
		k := chaveDo(t)
		if !garantidos[k] {
			if vagas == 0 {
				continue
			}
			vagas--
		}
		t.Nota = notas[k]
		saida = append(saida, t)
	}
	return saida
}

// comNotaDoAcerto devolve ao trecho do documento inteiro a nota do acerto: ali ela é medida pela pergunta crua, e o
// rodapé das fontes ordena por nota.
func comNotaDoAcerto(r Resultado, acertos []Trecho) Resultado {
	notas := make(map[string]float64, len(acertos))
	for _, t := range acertos {
		notas[chaveDo(t)] = t.Nota
	}
	for i, t := range r.Itens {
		r.Itens[i].Nota = max(t.Nota, notas[chaveDo(t)])
	}
	return r
}
