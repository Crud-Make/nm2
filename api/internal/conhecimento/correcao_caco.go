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
	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FonteCorrecoes é a FAQ do que a direção ensinou ao Caco, montada das linhas aprovadas de conhecimentos_propostos (spec
// 112); o trecho dela prevalece.
const FonteCorrecoes = "Correções do Caco"

// AnotarCorrecao grava a resposta certa da direção, que vale na hora: fica com autor, data e histórico, e troca o que já
// foi ensinado para a mesma pergunta e o de g.Substitui.
func (s *Servico) AnotarCorrecao(ctx context.Context, quem sessao.Identidade, g Sugestao) error {
	var contar func()
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) (err error) {
		_, contar, err = s.EnsinarNa(ctx, tx, quem, g)
		return err
	})
	if err == nil && contar != nil {
		contar()
	}
	return err
}

// EnsinarNa leva à base, na transação de quem chama, a resposta certa que a pessoa deu: a da direção vale na hora, a dos
// outros espera a decisão dela. Sem resposta certa, só retira o que a pessoa tinha ensinado pela mesma mensagem. foi diz se
// entrou na base ou na fila. contar dá o recado, a quem já tinha sugerido o mesmo, à direção que decide a proposta nova ou a quem
// corrigiu, do que houve com a regra de antes, e só pode rodar depois do commit; nil = ninguém a avisar.
func (s *Servico) EnsinarNa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, g Sugestao) (foi bool, contar func(), err error) {
	if !quem.Papel.Alcanca(sessao.Admin) {
		return proporNa(ctx, s, tx, quem, g)
	}
	g.Pergunta, g.Resposta = limparPar(g.Pergunta, g.Resposta)
	var anotada db.ConhecimentosProposto
	var sairam []string
	mudar := func(tx pgx.Tx) (_ []string, err error) {
		anotada, sairam, err = anotarNa(ctx, tx, quem, g)
		return sairam, err
	}
	if g.Pergunta == "" || g.Resposta == "" { // recado do Caco corrigido sem pergunta antes também não forma par
		ha, err := db.New(tx).EnsinouPelaMensagem(ctx, db.EnsinouPelaMensagemParams{TenantID: quem.TenantID, MensagemID: g.Mensagem, Quem: quem.UsuarioID})
		if err != nil {
			return false, nil, fmt.Errorf("ler o que a mensagem ensinou: %w", err)
		}
		if !ha {
			return false, nil, retirarSugestao(ctx, tx, quem, g.Mensagem, "")
		}
		mudar = func(tx pgx.Tx) ([]string, error) { return retirarNa(ctx, tx, quem, g.Mensagem) }
	}
	if err = mudarCorrecoesNa(ctx, tx, s, quem.TenantID, quem.UsuarioID, mudar); err != nil {
		return false, nil, err
	}
	return anotada.ID.Valid, func() {
		contarAQuemSugeriu(ctx, s, quem, anotada, fraseDeAprovada(g.Pergunta))
		if anotada.ID.Valid && (g.Mensagem.Valid || len(sairam) == 0 && g.Substitui != "") { // o cartão só promete o que sai; não saiu, avisa
			contarDaTroca(ctx, s, quem, anotada.ID, g.Pergunta, sairam)
		}
	}, retirarSugestao(ctx, tx, quem, g.Mensagem, chaveDoTexto(g.Resposta))
}

// retirarNa tira do ar o que a pessoa ensinou pela mensagem e, no lugar, devolve o que isso tinha tirado. São duas queries: numa só, a
// ordem das mudanças não é garantida e a chave única estouraria. A que a direção já tirou pela tela não traz a antiga de volta.
func retirarNa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, mensagem pgtype.UUID) ([]string, error) {
	q := db.New(tx)
	tiradas, err := q.RetirarEnsinamento(ctx, db.RetirarEnsinamentoParams{TenantID: quem.TenantID, MensagemID: mensagem, Quem: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("retirar ensinamento: %w", err)
	}
	if len(tiradas) == 0 {
		return nil, nil
	}
	if err := q.DevolverSubstituido(ctx, db.DevolverSubstituidoParams{TenantID: quem.TenantID, MensagemID: mensagem, Quem: quem.UsuarioID}); err != nil {
		return nil, fmt.Errorf("devolver o ensinamento de antes: %w", err)
	}
	return tiradas, nil
}

// anotarNa grava e já aprova a correção da direção; devolve a linha de antes da aprovação, que diz quem mais tinha sugerido
// o mesmo, e as perguntas que saem do ar.
func anotarNa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, g Sugestao) (anotada db.ConhecimentosProposto, tiradas []string, err error) {
	g.RespostaDada = "" // o que o Caco disse pode citar cliente, e a correção da direção não passa pelo CitaCaso
	p, err := sugerirNa(ctx, tx, quem, g)
	if err != nil {
		return anotada, nil, err
	}
	if anotada, err = lerProposta(ctx, tx, quem.TenantID, p.ID); err != nil {
		return anotada, nil, err
	}
	if g.Disse != "" {
		vigentes, err := db.New(tx).EnsinamentosVigentes(ctx, quem.TenantID)
		if err != nil {
			return anotada, nil, fmt.Errorf("ler ensinamentos: %w", err)
		}
		g.Substitui = saiuDe(g.Disse, g.Resposta, vigentes)
	}
	tiradas, err = aprovarNa(ctx, tx, quem, p.ID, Decisao{Pergunta: g.Pergunta, Resposta: g.Resposta, Substitui: g.Substitui, seValer: true})
	return anotada, tiradas, err
}

func mudarCorrecoes(ctx context.Context, s *Servico, tenant, quem pgtype.UUID, mudar func(tx pgx.Tx) ([]string, error)) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return mudarCorrecoesNa(ctx, tx, s, tenant, quem, mudar) })
}

// enfileirador põe na transação o job de indexar a fonte.
type enfileirador func(ctx context.Context, tx pgx.Tx, tenant, fonte pgtype.UUID) error

// mudarCorrecoesNa roda a mudança com a trava do escritório e remonta a FAQ na mesma transação: duas mudanças ao mesmo tempo
// não apagam uma à outra nem criam duas FAQs. mudar devolve as perguntas que deixam de responder já. A memória da avaliação cuja
// correção já não vale sai junto.
func mudarCorrecoesNa(ctx context.Context, tx pgx.Tx, s *Servico, tenant, quem pgtype.UUID, mudar func(tx pgx.Tx) ([]string, error)) error {
	faq, err := correcoesTravadas(ctx, tx, tenant)
	if err != nil {
		return err
	}
	tiradas, err := mudar(tx)
	if err != nil {
		return err
	}
	if err := remontarFAQ(ctx, tx, s.enfileirar, tenant, quem, faq, tiradas); err != nil {
		return err
	}
	return esquecerAsQueSairam(ctx, tx, s, tenant)
}

// correcoesTravadas prende as correções do escritório até o fim da transação e devolve a FAQ, com a tabela já igual a ela.
func correcoesTravadas(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID) (faq db.FonteDasCorrecoesRow, err error) {
	q := db.New(tx)
	if err := q.TravarCorrecoes(ctx, tenant); err != nil {
		return faq, fmt.Errorf("trava das correções: %w", err)
	}
	faq, err = q.FonteDasCorrecoes(ctx, db.FonteDasCorrecoesParams{TenantID: tenant, Nome: FonteCorrecoes})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return faq, fmt.Errorf("ler correções: %w", err)
	}
	return faq, conferirFAQ(ctx, q, tenant, faq.Texto)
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
func remontarFAQ(ctx context.Context, tx pgx.Tx, enfileirar enfileirador, tenant, quem pgtype.UUID, faq db.FonteDasCorrecoesRow, tiradas []string) error {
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
		return enfileirar(ctx, tx, tenant, f.ID)
	}
	if _, err := q.EditarFonte(ctx, db.EditarFonteParams{TenantID: tenant, ID: faq.ID,
		Texto: opcional(&texto), HashConteudo: pgtype.Text{String: hashDe([]byte(texto)), Valid: true}}); err != nil {
		return fmt.Errorf("editar correções: %w", err)
	}
	return enfileirar(ctx, tx, tenant, faq.ID)
}

// neutralizar tira o "##" de linha que pareça marcador da FAQ, para o texto da pessoa não injetar pares falsos.
func neutralizar(t string) string { return marcadorFAQ.ReplaceAllString(t, "$1: ") }

// limparPar deixa o par pronto para a FAQ, sem marcador falso e sem senha (spec 116, item 18); a pergunta fica numa linha só, que
// o marcador é por linha.
func limparPar(pergunta, resposta string) (string, string) {
	pergunta, resposta = strings.Join(strings.Fields(neutralizar(pergunta)), " "), strings.TrimSpace(neutralizar(resposta))
	return segredo.Trocar(pergunta), segredo.TrocarResposta(pergunta, resposta)
}

// chaveDoTexto é igual para textos que só diferem em acento, caixa, espaço e pontuação.
func chaveDoTexto(t string) string { return hashDe([]byte(semPontuacao(t))) }

func semPontuacao(t string) string {
	limpo := strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsNumber(r):
			return r
		case unicode.Is(unicode.Mn, r): // o acento solto pela NFD
			return -1
		}
		return ' '
	}, norm.NFD.String(strings.ToLower(t)))
	return strings.Join(strings.Fields(limpo), " ")
}
