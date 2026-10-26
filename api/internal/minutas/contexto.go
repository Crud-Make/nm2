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
)

// maxCharsContexto: teto do contexto, a 4 caracteres por token na conta de bolso.
const maxCharsContexto = 600_000

// motivoFalha é a falha que o advogado entende e resolve; vai para a minuta e para o aviso, sem dado pessoal.
type motivoFalha string

func (m motivoFalha) Error() string { return string(m) }

// contextoGeracao é o caso e a estrutura já anonimizados, os insumos da redação e a tabela para desfazer os marcadores.
type contextoGeracao struct {
	caso      string
	estrutura string
	insumos   insumos
	anon      *anonimizador
}

// montarContexto lê ficha, resumos, modelo (ou molde do lote), documentos e insumos, e anonimiza tudo antes de sair
// do servidor (item 7). O nome do cliente do molde também é tarjado: a peça dele não vai à IA com o nome real.
func (m *Modulo) montarContexto(ctx context.Context, mi db.Minuta) (contextoGeracao, error) {
	ficha, err := contato.LerFicha(ctx, m.pool, mi.TenantID, mi.ContatoID)
	if err != nil {
		return contextoGeracao{}, err
	}
	resumos, err := conversa.ResumosDoContato(ctx, m.pool, mi.TenantID, mi.ContatoID)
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
	caso := escreverCaso(mi, ficha.Nome, resumos, docs)
	estrutura := modelo.Texto
	nomes := []string{ficha.Nome}
	if temMolde {
		estrutura = mol.texto
		nomes = append(nomes, mol.nomeCliente)
	}
	if len(caso)+len(estrutura) > maxCharsContexto {
		return contextoGeracao{}, motivoFalha("O contexto passou do limite do modelo; escolha menos documentos.")
	}
	anon := novoAnonimizador(nomes...)
	in.orientacoes = tarjarTodos(anon, in.orientacoes)
	in.trechosEstilo = tarjarTodos(anon, in.trechosEstilo)
	return contextoGeracao{caso: anon.tarjar(caso), estrutura: anon.tarjar(estrutura), insumos: in, anon: anon}, nil
}

// escreverCaso é o pedido, o cliente, os resumos e os documentos, ainda com os dados reais.
func escreverCaso(mi db.Minuta, nome string, resumos []string, docs []db.ListarTextosDocumentosRow) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Pedido\nTítulo: %s\nInstrução do advogado: %s\n", mi.Titulo, mi.Instrucao)
	fmt.Fprintf(&b, "\n## Cliente\nNome: %s\n", nome)
	secao(&b, "Resumo das conversas com o cliente", strings.Join(resumos, "\n\n"))
	for i, d := range docs {
		secao(&b, fmt.Sprintf("Documento %d do processo", i+1), d.Texto)
	}
	return b.String()
}

func tarjarTodos(anon *anonimizador, textos []string) []string {
	out := make([]string, len(textos))
	for i, t := range textos {
		out[i] = anon.tarjar(t)
	}
	return out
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
