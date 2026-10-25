package minutas

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/conversa"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Tetos da chamada (rules/go.md: IA com teto de tokens). O contexto passa de 4 caracteres por token na conta de bolso.
const (
	maxTokensMinuta  = 16000
	maxCharsContexto = 600_000
)

// instrucoesMinuta é a parte estável do pedido (item 6 da spec: citação nunca inventada).
const instrucoesMinuta = `Você redige minutas de peças jurídicas brasileiras para um advogado revisar antes de assinar.
Regras:
- Use só os fatos do contexto. Não invente fato, data, valor ou parte.
- Cite lei, súmula ou julgado SOMENTE se o texto exato vier do contexto (pedido, modelo ou documentos). Qualquer outra
  fundamentação que a peça precisar vira a marcação [CONFERIR: tema] para o advogado pesquisar.
- Marcadores como [NOME_0001], [CPF_0001] ou [ENDERECO_0001] substituem dados pessoais: copie-os exatamente como vieram,
  sem traduzir nem completar.
- Com modelo de peça, siga a estrutura dele (seções, pedidos, fecho).
- Responda só com a minuta, em Markdown simples: # para títulos, - ou 1. para listas, **negrito** e *itálico*.`

// motivoFalha é a falha que o advogado entende e resolve; vai para a minuta e para o aviso, sem dado pessoal.
type motivoFalha string

func (m motivoFalha) Error() string { return string(m) }

// contextoGeracao é o pedido ao modelo já anonimizado e a tabela para desfazer os marcadores.
type contextoGeracao struct {
	pedido ia.Pedido
	anon   *anonimizador
}

// montarContexto lê ficha, resumos, modelo e documentos, e anonimiza tudo antes de sair do servidor (item 7).
func (m *Modulo) montarContexto(ctx context.Context, mi db.Minuta) (contextoGeracao, error) {
	ficha, err := contato.LerFicha(ctx, m.pool, mi.TenantID, mi.ContatoID)
	if err != nil {
		return contextoGeracao{}, err
	}
	resumos, err := conversa.ResumosDoContato(ctx, m.pool, mi.TenantID, mi.ContatoID)
	if err != nil {
		return contextoGeracao{}, err
	}
	modelo, err := m.textoModelo(ctx, mi)
	if err != nil {
		return contextoGeracao{}, err
	}
	docs, err := m.textosDocumentos(ctx, mi)
	if err != nil {
		return contextoGeracao{}, err
	}
	anon := novoAnonimizador(ficha.Nome)
	var b strings.Builder
	fmt.Fprintf(&b, "## Pedido\nTítulo: %s\nInstrução do advogado: %s\n", mi.Titulo, mi.Instrucao)
	fmt.Fprintf(&b, "\n## Cliente\nNome: %s\nContato (%s): %s\n", ficha.Nome, ficha.Canal, ficha.IDExterno)
	secao(&b, "Resumo das conversas com o cliente", strings.Join(resumos, "\n\n"))
	secao(&b, "Modelo de peça do escritório", modelo)
	for i, d := range docs {
		secao(&b, fmt.Sprintf("Documento %d do processo", i+1), d.Texto)
	}
	if b.Len() > maxCharsContexto {
		return contextoGeracao{}, motivoFalha("O contexto passou do limite do modelo; escolha menos documentos.")
	}
	return contextoGeracao{anon: anon, pedido: ia.Pedido{
		Modelo: ia.ModeloConversa, Estavel: instrucoesMinuta, MaxTokens: maxTokensMinuta,
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: anon.tarjar(b.String())}},
	}}, nil
}

func secao(b *strings.Builder, titulo, texto string) {
	if texto = strings.TrimSpace(texto); texto != "" {
		fmt.Fprintf(b, "\n## %s\n%s\n", titulo, texto)
	}
}

func (m *Modulo) textoModelo(ctx context.Context, mi db.Minuta) (string, error) {
	if !mi.ModeloID.Valid {
		return "", nil
	}
	mod, err := db.New(m.pool).AcharModelo(ctx, db.AcharModeloParams{TenantID: mi.TenantID, ID: mi.ModeloID})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", motivoFalha("O modelo de peça escolhido não existe mais.")
	}
	if err != nil {
		return "", fmt.Errorf("achar modelo: %w", err)
	}
	if mod.Estado != "pronto" {
		return "", motivoFalha("O modelo de peça " + mod.Nome + " não está pronto (" + mod.Estado + ").")
	}
	return mod.Texto, nil
}

// textosDocumentos só segue com todos os escolhidos prontos: não gera com contexto faltando.
func (m *Modulo) textosDocumentos(ctx context.Context, mi db.Minuta) ([]db.ListarTextosDocumentosRow, error) {
	if len(mi.DocumentoIds) == 0 {
		return nil, nil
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
	return docs, nil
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
