package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/text/unicode/norm"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FonteCorrecoes é a FAQ do que a direção ensinou ao Caco, montada das linhas aprovadas de conhecimentos_propostos (spec
// 112); o trecho dela prevalece.
const FonteCorrecoes = "Correções do Caco"

// AnotarCorrecao grava a resposta certa da direção, que vale na hora: fica com autor, data e histórico, e troca o que já
// foi ensinado para a mesma pergunta.
func (s *Servico) AnotarCorrecao(ctx context.Context, quem sessao.Identidade, pergunta, resposta string) error {
	pergunta, resposta = limparPergunta(pergunta), limparResposta(resposta)
	if pergunta == "" || resposta == "" { // recado do Caco corrigido sem pergunta antes: não há par, fica só a memória dele
		return nil
	}
	var anotada db.ConhecimentosProposto
	err := s.mudarCorrecoes(ctx, quem.TenantID, quem.UsuarioID, func(tx pgx.Tx) ([]string, error) {
		id, err := sugerirNa(ctx, tx, quem, Sugestao{Pergunta: pergunta, Resposta: resposta})
		if err != nil {
			return nil, err
		}
		if anotada, err = lerProposta(ctx, tx, quem.TenantID, id); err != nil {
			return nil, err
		}
		return aprovarNa(ctx, tx, quem, id, Decisao{Pergunta: pergunta, Resposta: resposta})
	})
	if err == nil { // só há a quem contar quando a mesma correção já esperava na fila
		s.contarAQuemSugeriu(ctx, quem, anotada, fraseDeAprovada(pergunta))
	}
	return err
}

// mudarCorrecoes roda a mudança com a trava do escritório e remonta a FAQ na mesma transação: duas mudanças ao mesmo tempo
// não apagam uma à outra nem criam duas FAQs. mudar devolve as perguntas que deixam de responder já.
func (s *Servico) mudarCorrecoes(ctx context.Context, tenant, quem pgtype.UUID, mudar func(tx pgx.Tx) ([]string, error)) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.TravarCorrecoes(ctx, tenant); err != nil {
			return fmt.Errorf("trava das correções: %w", err)
		}
		faq, err := q.FonteDasCorrecoes(ctx, db.FonteDasCorrecoesParams{TenantID: tenant, Nome: FonteCorrecoes})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("ler correções: %w", err)
		}
		if err := conferirFAQ(ctx, q, tenant, faq.Texto); err != nil {
			return err
		}
		tiradas, err := mudar(tx)
		if err != nil {
			return err
		}
		return s.remontarFAQ(ctx, tx, tenant, quem, faq, tiradas)
	})
}

// conferirFAQ traz para a tabela o que a direção mudou na FAQ pela tela e os pares de antes da spec 112: a FAQ é o que
// está no ar, então o par que só ela tem é adotado e o que saiu dela vira histórico.
func conferirFAQ(ctx context.Context, q *db.Queries, tenant pgtype.UUID, texto string) error {
	vigentes, err := q.EnsinamentosVigentes(ctx, tenant)
	if err != nil {
		return fmt.Errorf("ler ensinamentos: %w", err)
	}
	pares, ordem := paresPorChave(texto)
	var sairam []string
	for _, v := range vigentes {
		if pares[v.PerguntaChave] == (parDaFAQ{v.Pergunta, v.Resposta}) {
			delete(pares, v.PerguntaChave)
			continue
		}
		sairam = append(sairam, v.PerguntaChave)
	}
	adotar := db.AdotarParesParams{TenantID: tenant}
	for _, chave := range ordem {
		if p, falta := pares[chave]; falta {
			adotar.Perguntas, adotar.Chaves = append(adotar.Perguntas, p.pergunta), append(adotar.Chaves, chave)
			adotar.Respostas, adotar.RespostasChaves = append(adotar.Respostas, p.resposta), append(adotar.RespostasChaves, chaveDoTexto(p.resposta))
		}
	}
	if len(sairam) > 0 {
		if _, err := q.SubstituirEnsinamentos(ctx, db.SubstituirEnsinamentosParams{TenantID: tenant, Chaves: sairam}); err != nil {
			return fmt.Errorf("registrar o que saiu da FAQ: %w", err)
		}
	}
	if len(adotar.Chaves) > 0 {
		if err := q.AdotarPares(ctx, adotar); err != nil {
			return fmt.Errorf("registrar os pares da FAQ: %w", err)
		}
	}
	return nil
}

// paresPorChave junta os pares da mesma pergunta e devolve as chaves na ordem do texto.
func paresPorChave(texto string) (pares map[string]parDaFAQ, ordem []string) {
	pares = map[string]parDaFAQ{}
	for _, p := range paresDaFAQ(texto) {
		chave := chaveDoTexto(p.pergunta)
		if antes, ha := pares[chave]; ha { // a mesma pergunta duas vezes: as duas respostas continuam no ar
			p.resposta = antes.resposta + "\n\n" + p.resposta
		} else {
			ordem = append(ordem, chave)
		}
		pares[chave] = p
	}
	return pares, ordem
}

// remontarFAQ regrava a FAQ com o que vale e põe o job de indexar; sem nada valendo, arquiva.
func (s *Servico) remontarFAQ(ctx context.Context, tx pgx.Tx, tenant, quem pgtype.UUID, faq db.FonteDasCorrecoesRow, tiradas []string) error {
	q := db.New(tx)
	vigentes, err := q.EnsinamentosVigentes(ctx, tenant)
	if err != nil {
		return fmt.Errorf("ler ensinamentos: %w", err)
	}
	var b strings.Builder
	for _, v := range vigentes {
		b.WriteString("## Pergunta: " + v.Pergunta + "\n## Resposta: " + v.Resposta + "\n\n")
	}
	texto := strings.TrimSuffix(b.String(), "\n")
	if faq.ID.Valid && len(tiradas) > 0 {
		if err := q.TirarDaVersaoNoAr(ctx, db.TirarDaVersaoNoArParams{TenantID: tenant, FonteID: faq.ID, Perguntas: tiradas}); err != nil {
			return fmt.Errorf("tirar correção do ar: %w", err)
		}
	}
	switch {
	case texto == "" && !faq.ID.Valid:
		return nil
	case texto == "":
		if _, err := q.ArquivarFonte(ctx, db.ArquivarFonteParams{TenantID: tenant, ID: faq.ID}); err != nil {
			return fmt.Errorf("arquivar correções: %w", err)
		}
		return nil
	case !faq.ID.Valid:
		f, err := criarFonte(ctx, tx, db.CriarFonteParams{TenantID: tenant, Nome: FonteCorrecoes, Tipo: tipoFAQ,
			Texto: texto, HashConteudo: hashDe([]byte(texto)), CriadaPor: quem, Interno: true})
		if err != nil {
			return err
		}
		return s.enfileirar(ctx, tx, tenant, f.ID)
	}
	if _, err := q.EditarFonte(ctx, db.EditarFonteParams{TenantID: tenant, ID: faq.ID,
		Texto: opcional(&texto), HashConteudo: pgtype.Text{String: hashDe([]byte(texto)), Valid: true}}); err != nil {
		return fmt.Errorf("editar correções: %w", err)
	}
	return s.enfileirar(ctx, tx, tenant, faq.ID)
}

// neutralizar tira o "##" de linha que pareça marcador da FAQ, para o texto da pessoa não injetar pares falsos.
func neutralizar(t string) string { return marcadorFAQ.ReplaceAllString(t, "$1: ") }

func limparPergunta(t string) string { return strings.Join(strings.Fields(neutralizar(t)), " ") } // o marcador é por linha

func limparResposta(t string) string { return strings.TrimSpace(neutralizar(t)) }

// chaveDoTexto é igual para textos que só diferem em acento, caixa, espaço e pontuação.
func chaveDoTexto(t string) string {
	limpo := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsNumber(r):
			return r
		case unicode.Is(unicode.Mn, r): // o acento solto pela NFD
			return -1
		}
		return ' '
	}, norm.NFD.String(strings.ToLower(t)))
	return hashDe([]byte(strings.Join(strings.Fields(limpo), " ")))
}
