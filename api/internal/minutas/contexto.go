package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// maxCharsContexto: teto do contexto, a 4 caracteres por token na conta de bolso.
const maxCharsContexto = 600_000

// motivoContextoGrande: caso e estrutura passaram do teto; no chat vira motivoConversaGrande.
const motivoContextoGrande motivoFalha = "O contexto passou do limite do modelo; escolha menos documentos."

// motivoFalha é a falha que o advogado entende e resolve; vai para a minuta e para o aviso, sem dado pessoal.
type motivoFalha string

func (m motivoFalha) Error() string { return string(m) }

// contextoGeracao é o caso e a estrutura já anonimizados, os insumos da redação e a tabela para desfazer os marcadores.
type contextoGeracao struct {
	caso      string
	estrutura string
	insumos   insumos
	anon      *anonimizador
	// legislacao são os artigos escolhidos (spec 056, item 18), fora da tarja: lei é pública.
	legislacao string
	// jurimetria é o resumo da estatística do escritório nas varas e áreas do cliente (spec 066-F), fora da tarja:
	// só agregados.
	jurimetria string
	// colunas da análise em lote (spec 056, item 26) e as mesmas perguntas tarjadas, como vão para a IA.
	colunas, perguntas []string
}

// montarContexto lê ficha, resumos, modelo (ou molde do lote), documentos e insumos, e anonimiza tudo antes de sair
// do servidor (item 7). O molde do lote já chega sem os dados do cliente dele.
func (m *Modulo) montarContexto(ctx context.Context, mi db.Minuta) (contextoGeracao, error) {
	colunas, err := m.colunasDoLote(ctx, mi)
	if err != nil {
		return contextoGeracao{}, err
	}
	nome, hist, err := m.lerCliente(ctx, mi)
	if err != nil {
		return contextoGeracao{}, err
	}
	modelo, err := m.lerModelo(ctx, mi)
	if err != nil {
		return contextoGeracao{}, err
	}
	mol, temMolde, err := m.lerMolde(ctx, mi)
	if err != nil {
		return contextoGeracao{}, err
	}
	docs, err := m.textosDocumentos(ctx, mi)
	if err != nil {
		return contextoGeracao{}, err
	}
	in, err := m.lerInsumos(ctx, mi, modelo.Orientacao)
	if err != nil {
		return contextoGeracao{}, err
	}
	b := brutos{caso: escreverCaso(mi, nome, hist, docs), estrutura: modelo.Texto, docs: docs, in: in,
		origemEstrutura: "o modelo " + modelo.Nome}
	if temMolde {
		b.estrutura, b.origemEstrutura = mol, "o molde do lote"
	}
	if len(b.caso)+len(b.estrutura) > maxCharsContexto {
		return contextoGeracao{}, motivoContextoGrande
	}
	c, err := b.tarjar(mi.Sigilosa, nome)
	if err != nil {
		return c, err
	}
	c.colunas, c.perguntas = colunas, perguntasTarjadas(c.anon, colunas)
	if c.legislacao, err = m.legislacaoDa(ctx, mi); err != nil {
		return c, err
	}
	// Jurimetria é contexto opcional: se falhar, a minuta sai sem ela.
	if c.jurimetria, err = processo.ResumoJurimetria(ctx, m.pool, mi.TenantID, mi.ContatoID); err != nil {
		slog.WarnContext(ctx, "jurimetria fora da minuta", "erro", err)
		c.jurimetria = ""
	}
	return c, nil
}

// lerCliente devolve o nome do cliente e o histórico: os resumos das conversas e, na minuta que veio de um chat ou de
// uma análise, a seção da origem (spec 056, item 6).
func (m *Modulo) lerCliente(ctx context.Context, mi db.Minuta) (string, historico, error) {
	ficha, err := contato.LerFicha(ctx, m.pool, mi.TenantID, mi.ContatoID)
	if err != nil {
		return "", historico{}, err
	}
	resumos, err := conversa.ResumosDoContato(ctx, m.pool, mi.TenantID, mi.ContatoID)
	if err != nil {
		return "", historico{}, err
	}
	origem, err := m.textoOrigem(ctx, mi)
	if err != nil {
		return "", historico{}, err
	}
	relatorio, err := m.relatorioAnexado(ctx, mi)
	return ficha.Nome, historico{resumos: resumos, origem: origem + relatorio}, err
}

// historico é o que o caso já tem além do pedido e dos documentos, ainda com os dados reais.
type historico struct {
	resumos []string
	origem  string
}

// brutos é o contexto ainda com os dados reais; origemEstrutura é como o motivo nomeia o modelo ou o molde.
type brutos struct {
	caso, estrutura, origemEstrutura string
	docs                             []db.ListarTextosDocumentosRow
	in                               insumos
}

// tarjar anonimiza tudo e barra a geração se a tarja deixar dado pessoal para trás (item 14): cada pedaço passa
// pela guarda com o nome que o advogado reconhece no motivo.
func (b brutos) tarjar(sigilosa bool, nome string) (contextoGeracao, error) {
	anon := novoAnonimizador(nome)
	if sigilosa {
		anon = novoAnonimizadorSigiloso(nome)
	}
	for _, d := range b.docs {
		if _, err := anon.tarjarGuardado(d.Texto, "o documento "+d.NomeArquivo); err != nil {
			return contextoGeracao{}, motivoFalha(err.Error())
		}
	}
	c := contextoGeracao{insumos: b.in, anon: anon}
	var err error
	if c.caso, err = anon.tarjarGuardado(b.caso, "o pedido ou as conversas"); err != nil {
		return contextoGeracao{}, motivoFalha(err.Error())
	}
	if c.estrutura, err = anon.tarjarGuardado(b.estrutura, b.origemEstrutura); err != nil {
		return contextoGeracao{}, motivoFalha(err.Error())
	}
	if c.insumos.orientacoes, err = tarjarTodos(anon, b.in.orientacoes, "as orientações"); err != nil {
		return contextoGeracao{}, err
	}
	if c.insumos.trechosEstilo, err = tarjarTodos(anon, b.in.trechosEstilo, "as peças de estilo"); err != nil {
		return contextoGeracao{}, err
	}
	if c.insumos.perfil, err = anon.tarjarComPessoas(b.in.perfil, "o perfil de escrita"); err != nil {
		return contextoGeracao{}, motivoFalha(err.Error())
	}
	return c, nil
}

// escreverCaso é o pedido, o cliente, os resumos e os documentos, ainda com os dados reais.
func escreverCaso(mi db.Minuta, nome string, h historico, docs []db.ListarTextosDocumentosRow) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Pedido\nTítulo: %s\nInstrução do advogado: %s\n", mi.Titulo, mi.Instrucao)
	fmt.Fprintf(&b, "\n## Cliente\nNome: %s\n", nome)
	secao(&b, "Resumo das conversas com o cliente", strings.Join(h.resumos, "\n\n"))
	b.WriteString(h.origem)
	for i, d := range docs {
		secao(&b, fmt.Sprintf("Documento %d do processo", i+1), d.Texto)
	}
	return b.String()
}

// tarjarTodos tarja orientações e peças de estilo também com os nomes de terceiros: vêm de outros casos e o advogado
// não as revê a cada minuta. O mesmo anonimizador numera os marcadores, então o devolver os desfaz na resposta.
func tarjarTodos(anon *anonimizador, textos []string, origem string) ([]string, error) {
	out := make([]string, len(textos))
	for i, t := range textos {
		var err error
		if out[i], err = anon.tarjarComPessoas(t, origem); err != nil {
			return nil, motivoFalha(err.Error())
		}
	}
	return out, nil
}

func secao(b *strings.Builder, titulo, texto string) {
	if texto = strings.TrimSpace(texto); texto != "" {
		fmt.Fprintf(b, "\n## %s\n%s\n", titulo, texto)
	}
}

// lerModelo devolve o modelo escolhido (texto e orientação); sem modelo, vazio.
func (m *Modulo) lerModelo(ctx context.Context, mi db.Minuta) (db.AcharModeloRow, error) {
	if !mi.ModeloID.Valid {
		return db.AcharModeloRow{}, nil
	}
	mod, err := db.New(m.pool).AcharModelo(ctx, db.AcharModeloParams{TenantID: mi.TenantID, ID: mi.ModeloID})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.AcharModeloRow{}, motivoFalha("O modelo de peça escolhido não existe mais.")
	}
	if err != nil {
		return db.AcharModeloRow{}, fmt.Errorf("achar modelo: %w", err)
	}
	if mod.Estado != "pronto" {
		return db.AcharModeloRow{}, motivoFalha("O modelo de peça " + mod.Nome + " não está pronto (" + mod.Estado + ").")
	}
	return mod, nil
}

// textosDocumentos só segue com todos os escolhidos prontos, os do processo e os da Biblioteca: não gera com
// contexto faltando.
func (m *Modulo) textosDocumentos(ctx context.Context, mi db.Minuta) ([]db.ListarTextosDocumentosRow, error) {
	if len(mi.DocumentoIds) == 0 {
		return m.textosBiblioteca(ctx, mi)
	}
	docs, err := db.New(m.pool).ListarTextosDocumentos(ctx, db.ListarTextosDocumentosParams{
		TenantID: mi.TenantID, ContatoID: mi.ContatoID, Ids: mi.DocumentoIds,
	})
	if err != nil {
		return nil, fmt.Errorf("textos dos documentos: %w", err)
	}
	prontos := make(map[pgtype.UUID]bool, len(docs))
	for _, d := range docs {
		prontos[d.ID] = true
	}
	for _, id := range mi.DocumentoIds {
		if !prontos[id] {
			return nil, m.motivoDocumento(ctx, mi, id)
		}
	}
	bib, err := m.textosBiblioteca(ctx, mi)
	return append(docs, bib...), err
}

// motivoDocumento diz qual arquivo barrou a geração e por quê.
func (m *Modulo) motivoDocumento(ctx context.Context, mi db.Minuta, id pgtype.UUID) error {
	a, err := db.New(m.pool).AcharArquivo(ctx, db.AcharArquivoParams{TenantID: mi.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return motivoFalha("Um documento escolhido foi apagado.")
	}
	if err != nil {
		return fmt.Errorf("achar documento: %w", err)
	}
	estados := map[string]string{"extraindo": "ainda está sendo lido", "ilegivel": "está ilegível", "grande_demais": "é grande demais"}
	return motivoFalha("O documento " + a.NomeArquivo + " " + estados[a.Estado] + "; a minuta não foi gerada com o contexto faltando.")
}
