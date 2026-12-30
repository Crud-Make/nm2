package conhecimento

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Estados do que foi ensinado (CHECK da 0254).
const (
	propostaAberta  = "proposta"
	propostaVencida = "vencida"
)

// parecidosMaximo é quanto da base a direção vê ao lado da proposta.
const parecidosMaximo = 5

// Sugestao é o que alguém ensina ao Caco; Mensagem é a resposta dele que foi corrigida, inválida quando não há. Substitui é a
// pergunta já ensinada que a direção viu no cartão que sai; Disse é a resposta corrigida, só para achar de que ensinamento ela
// saiu: não é gravada.
type Sugestao struct {
	Pergunta, RespostaDada, Resposta, Substitui, Disse string
	Mensagem                                           pgtype.UUID
}

// Proposta é o schema PropostaConhecimento do contrato.
type Proposta struct {
	ID               string     `json:"id"`
	Pergunta         string     `json:"pergunta"`
	RespostaDada     string     `json:"respostaDada,omitempty"`
	RespostaSugerida string     `json:"respostaSugerida"`
	Resposta         string     `json:"resposta,omitempty"` // a que a direção aprovou
	Autores          []string   `json:"autores"`
	Estado           string     `json:"estado"`
	DecididaPor      string     `json:"decididaPor,omitempty"`
	DecididaEm       *time.Time `json:"decididaEm,omitempty"`
	Motivo           string     `json:"motivo,omitempty"`
	ValeAte          string     `json:"valeAte,omitempty"`
	CriadaEm         time.Time  `json:"criadaEm"`
}

// Parecido é o que a base já diz sobre o assunto; Pergunta só vem no que foi ensinado, que a aprovação pode substituir.
type Parecido struct {
	Fonte    string `json:"fonte"`
	Conteudo string `json:"conteudo"`
	Situacao string `json:"situacao,omitempty"`
	Pergunta string `json:"pergunta,omitempty"`
}

// Sugerir põe a correção na fila da direção e troca a que a pessoa já tinha feito da mesma mensagem; sem resposta certa, só
// retira a anterior. Devolve false quando não há o que propor ou o texto cita um caso (spec 112, item 7).
func (s *Servico) Sugerir(ctx context.Context, quem sessao.Identidade, g Sugestao) (foi bool, err error) {
	var contar func()
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) (err error) {
		foi, contar, err = proporNa(ctx, s, tx, quem, g)
		return err
	})
	if err != nil {
		return false, err
	}
	if contar != nil {
		contar()
	}
	return foi, nil
}

// proporNa devolve em contar o recado à direção, só da proposta que ainda não estava na fila; roda depois do commit.
func proporNa(ctx context.Context, s *Servico, tx pgx.Tx, quem sessao.Identidade, g Sugestao) (foi bool, contar func(), err error) {
	pergunta, resposta := limparPar(g.Pergunta, g.Resposta)
	cita := false
	if foi = pergunta != "" && resposta != ""; foi {
		if cita, err = CitaCaso(ctx, tx, quem.TenantID, g.Pergunta, g.RespostaDada, g.Resposta); err != nil {
			return false, nil, err
		}
	}
	if !foi || cita {
		return false, nil, retirarSugestao(ctx, tx, quem, g.Mensagem, "")
	}
	if err := retirarSugestao(ctx, tx, quem, g.Mensagem, chaveDoTexto(resposta)); err != nil {
		return false, nil, err
	}
	g.Pergunta, g.Resposta = pergunta, resposta
	p, err := sugerirNa(ctx, tx, quem, g)
	if err != nil {
		return false, nil, err
	}
	slog.InfoContext(ctx, "conhecimento.proposto", "tenant_id", quem.TenantID.String(), "nova", p.Nova)
	if p.Nova {
		contar = func() {
			contarADirecao(ctx, s, quem, p.ID, fmt.Sprintf("Sugeriram uma resposta nova para %q. Aprove, ajuste ou recuse em Conhecimento.", cortarRunas(pergunta, 200)))
		}
	}
	return true, contar, nil
}

// retirarSugestao tira a que a pessoa fez da mesma mensagem, menos a de resposta com a chave manter.
func retirarSugestao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, mensagem pgtype.UUID, manter string) error {
	if err := db.New(tx).RetirarSugestao(ctx, db.RetirarSugestaoParams{TenantID: quem.TenantID, AutorID: quem.UsuarioID,
		MensagemID: mensagem, Manter: manter}); err != nil {
		return fmt.Errorf("retirar sugestão anterior: %w", err)
	}
	return nil
}

func sugerirNa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, g Sugestao) (db.SugerirConhecimentoRow, error) {
	p, err := db.New(tx).SugerirConhecimento(ctx, db.SugerirConhecimentoParams{TenantID: quem.TenantID, Pergunta: g.Pergunta,
		PerguntaChave: chaveDoTexto(g.Pergunta), RespostaDada: segredo.TrocarResposta(g.Pergunta, g.RespostaDada), RespostaSugerida: g.Resposta,
		RespostaChave: chaveDoTexto(g.Resposta), AutorID: quem.UsuarioID, MensagemID: g.Mensagem})
	if err != nil {
		return p, fmt.Errorf("gravar sugestão: %w", err)
	}
	return p, nil
}

// ListarPropostas devolve a fila da direção (o que espera decisão e o que venceu) ou o histórico.
func (s *Servico) ListarPropostas(ctx context.Context, tenant pgtype.UUID, historico bool) ([]Proposta, error) {
	linhas, err := db.New(s.pool).ListarPropostas(ctx, db.ListarPropostasParams{TenantID: tenant, Historico: historico})
	if err != nil {
		return nil, fmt.Errorf("listar propostas: %w", err)
	}
	var pessoas []pgtype.UUID
	for _, l := range linhas {
		pessoas = append(append(pessoas, l.OutrosAutores...), l.AutorID, l.DecididoPor)
	}
	pessoas = slices.DeleteFunc(pessoas, func(p pgtype.UUID) bool { return !p.Valid })
	nomes, err := s.nomes(ctx, tenant, pessoas)
	if err != nil {
		return nil, fmt.Errorf("nomes das propostas: %w", err)
	}
	itens := make([]Proposta, 0, len(linhas))
	for _, l := range linhas {
		itens = append(itens, paraProposta(l, nomes))
	}
	return itens, nil
}

func paraProposta(l db.ConhecimentosProposto, nomes map[pgtype.UUID]string) Proposta {
	p := Proposta{ID: l.ID.String(), Pergunta: l.Pergunta, RespostaDada: l.RespostaDada, RespostaSugerida: l.RespostaSugerida,
		Resposta: l.Resposta, Autores: []string{}, Estado: l.Estado, DecididaPor: nomes[l.DecididoPor], DecididaEm: momento(l.DecididoEm),
		Motivo: l.Motivo, CriadaEm: l.CriadoEm.Time}
	for _, id := range autoresDe(l) {
		if nome := nomes[id]; nome != "" {
			p.Autores = append(p.Autores, nome)
		}
	}
	if l.ValeAte.Valid {
		p.ValeAte = l.ValeAte.Time.Format(formatoData)
	}
	return p
}

func autoresDe(l db.ConhecimentosProposto) []pgtype.UUID {
	if !l.AutorID.Valid {
		return l.OutrosAutores
	}
	return append([]pgtype.UUID{l.AutorID}, l.OutrosAutores...)
}

func lerProposta(ctx context.Context, d db.DBTX, tenant, id pgtype.UUID) (db.ConhecimentosProposto, error) {
	p, err := db.New(d).LerProposta(ctx, db.LerPropostaParams{TenantID: tenant, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return p, ErrNaoEncontrada
	}
	if err != nil {
		return p, fmt.Errorf("ler proposta: %w", err)
	}
	return p, nil
}

// Parecidos busca na base o que já existe sobre a pergunta da proposta, para a direção dizer se é o mesmo assunto.
func (s *Servico) Parecidos(ctx context.Context, tenant, id pgtype.UUID) ([]Parecido, error) {
	p, err := lerProposta(ctx, s.pool, tenant, id)
	if err != nil {
		return nil, err
	}
	r, err := s.Buscar(ComDirecao(ctx), tenant, "", cortarRunas(p.Pergunta, perguntaMaxima), parecidosMaximo, true)
	if err != nil {
		return nil, err
	}
	itens := make([]Parecido, 0, len(r.Itens))
	for _, t := range r.Itens {
		q := Parecido{Fonte: t.Fonte, Conteudo: t.Conteudo, Situacao: t.Situacao}
		if t.Fonte == FonteCorrecoes {
			if pergunta, resposta, ok := strings.Cut(strings.TrimPrefix(t.Conteudo, "Pergunta: "), "\nResposta: "); ok {
				q.Pergunta, q.Conteudo = pergunta, resposta
			}
		}
		itens = append(itens, q)
	}
	return itens, nil
}

// ErrNaoEnsinado é a troca pedida do que o Caco não aprendeu ou já não vale.
var ErrNaoEnsinado = errors.New("conhecimento: a pergunta a substituir não é um ensinamento que vale")

// Ensinados lê na FAQ, que é o que está no ar, o que a pergunta nova encontra (spec 116, item 28): saem o de mesma pergunta e o de
// substitui; sem substitui que valha, parecidos são os outros do mesmo assunto.
func (s *Servico) Ensinados(ctx context.Context, tenant pgtype.UUID, pergunta, substitui string) (saem, parecidos []Parecido, err error) {
	faq, err := db.New(s.pool).FonteDasCorrecoes(ctx, db.FonteDasCorrecoesParams{TenantID: tenant, Nome: FonteCorrecoes})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, fmt.Errorf("ler correções: %w", err)
	}
	pares, _ := paresPorChave(faq.Texto)
	var invalida error
	if _, vale := pares[chaveDoTexto(substitui)]; substitui != "" && !vale {
		invalida = ErrNaoEnsinado
	}
	tirar := func(pergunta string, para []Parecido) []Parecido {
		chave := chaveDoTexto(pergunta)
		p, vale := pares[chave]
		if !vale {
			return para
		}
		delete(pares, chave)
		return append(para, Parecido{Fonte: FonteCorrecoes, Pergunta: p.pergunta, Conteudo: p.resposta})
	}
	saem = tirar(substitui, tirar(pergunta, nil))
	if len(pares) == 0 || substitui != "" && invalida == nil {
		return saem, nil, invalida
	}
	// Só na FAQ: nos primeiros da base inteira, o resto do material deixaria a regra antiga de fora.
	b := busca{tenant: tenant, direcao: true, areas: AreasDe(ctx), pergunta: cortarRunas(pergunta, perguntaMaxima),
		fontes: []pgtype.UUID{faq.ID}, limite: parecidosMaximo, fonteDe: map[string]pgtype.UUID{}}
	r, err := s.buscarHibrido(ctx, &b)
	if err != nil {
		return saem, nil, errors.Join(invalida, fmt.Errorf("ensinamentos parecidos: %w", err))
	}
	for _, t := range r.Itens {
		achada, _, _ := strings.Cut(strings.TrimPrefix(t.Conteudo, "Pergunta: "), "\nResposta: ")
		parecidos = tirar(achada, parecidos)
	}
	return saem, parecidos, invalida
}

func cortarRunas(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// respostaAtual é a que vale para a proposta sem ajuste: a aprovada antes de vencer ou a sugerida.
func respostaAtual(p db.ConhecimentosProposto) string { return cmp.Or(p.Resposta, p.RespostaSugerida) }
