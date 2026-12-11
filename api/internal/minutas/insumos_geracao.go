package minutas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
)

// Estilo da minuta (item 4): o perfil de escrita escolhido (spec 056, item 11); sem ele, próprio com 3 ou mais peças
// do advogado prontas; senão neutro.
const (
	EstiloProprio  = "proprio"
	EstiloNeutro   = "neutro"
	EstiloPerfil   = "perfil"
	pecasEstiloMin = 3
	charsPorTrecho = 6000
)

// insumos são as orientações que a redação segue além do caso: habilidades, orientação do modelo e estilo.
type insumos struct {
	orientacoes      []string
	habilidadeIDs    []pgtype.UUID
	orientacaoModelo bool
	estilo           string
	perfil           string // seção "Perfil de escrita", só com estilo perfil
	trechosEstilo    []string
}

// lerInsumos junta as habilidades ativas do escritório e o estilo de quem pediu (o agente pede em estilo neutro).
func (m *Modulo) lerInsumos(ctx context.Context, mi db.Minuta, orientacaoModelo string) (insumos, error) {
	q := db.New(m.pool)
	habs, err := q.ListarHabilidadesAtivas(ctx, mi.TenantID)
	if err != nil {
		return insumos{}, fmt.Errorf("habilidades ativas: %w", err)
	}
	in := insumos{estilo: EstiloNeutro, habilidadeIDs: make([]pgtype.UUID, 0, len(habs))}
	for _, h := range habs {
		in.orientacoes = append(in.orientacoes, h.Nome+": "+h.Texto)
		in.habilidadeIDs = append(in.habilidadeIDs, h.ID)
	}
	if o := strings.TrimSpace(orientacaoModelo); o != "" {
		in.orientacoes = append(in.orientacoes, "Orientação do modelo de peça: "+o)
		in.orientacaoModelo = true
	}
	teses, err := m.tesesParaGeracao(ctx, mi)
	if err != nil {
		return insumos{}, err
	}
	in.orientacoes = append(in.orientacoes, teses...)
	if !mi.CriadaPor.Valid {
		return in, nil
	}
	if usou, err := m.lerPerfil(ctx, mi, &in); usou || err != nil {
		return in, err
	}
	pecas, err := q.ListarTextosEstilo(ctx, db.ListarTextosEstiloParams{TenantID: mi.TenantID, CriadoPor: mi.CriadaPor})
	if err != nil {
		return insumos{}, fmt.Errorf("peças de estilo: %w", err)
	}
	if len(pecas) < pecasEstiloMin {
		return in, nil
	}
	in.estilo = EstiloProprio
	for _, p := range pecas {
		in.trechosEstilo = append(in.trechosEstilo, cortar(p, charsPorTrecho))
	}
	return in, nil
}

// lerPerfil põe o perfil de escrita da minuta no lugar do estilo automático; o perfil apagado (ou nenhum) devolve
// falso e a geração segue sem perfil.
func (m *Modulo) lerPerfil(ctx context.Context, mi db.Minuta, in *insumos) (bool, error) {
	if !mi.PerfilID.Valid {
		return false, nil
	}
	q := db.New(m.pool)
	r, err := q.AcharPerfilEscrita(ctx, db.AcharPerfilEscritaParams{TenantID: mi.TenantID, ID: mi.PerfilID, DonoID: mi.CriadaPor})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("achar perfil: %w", err)
	}
	campos, err := lerCampos(r.Campos)
	if err != nil {
		return false, fmt.Errorf("ler campos do perfil %s: %w", r.ID.String(), err)
	}
	// Só as peças prontas: a que ainda extrai ou ficou ilegível fica de fora.
	textos, err := q.ListarTextosPecasPerfil(ctx, db.ListarTextosPecasPerfilParams{TenantID: mi.TenantID, PerfilID: mi.PerfilID})
	if err != nil {
		return false, fmt.Errorf("peças do perfil: %w", err)
	}
	in.estilo, in.perfil = EstiloPerfil, textoPerfil(campos)
	for _, t := range textos {
		in.trechosEstilo = append(in.trechosEstilo, cortar(t, charsPorTrecho))
	}
	return true, nil
}

// cortar devolve o começo do texto sem partir uma letra no meio.
func cortar(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return strings.ToValidUTF8(s[:n], "")
}

// parteDoMolde substitui os dados pessoais do cliente do molde; o devolver não o reconhece, então o dado do outro
// cliente nunca volta ao texto desta minuta.
const parteDoMolde = "[PARTE DO MOLDE]"

// lerMolde devolve a versão atual da minuta aprovada como molde do lote (item 9), sem o nome do cliente dela, os nomes
// de terceiros e o que os padrões pegam.
// Só acha molde em lote já aprovado; antes disso (ou fora de lote) a estrutura é a do modelo.
func (m *Modulo) lerMolde(ctx context.Context, mi db.Minuta) (string, bool, error) {
	if !mi.LoteID.Valid {
		return "", false, nil
	}
	r, err := db.New(m.pool).AcharMoldeDoLote(ctx, db.AcharMoldeDoLoteParams{TenantID: mi.TenantID, LoteID: mi.LoteID})
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("achar molde do lote: %w", err)
	}
	var doc No
	if err := json.Unmarshal(r.Conteudo, &doc); err != nil {
		return "", false, fmt.Errorf("ler molde do lote: %w", err)
	}
	ficha, err := contato.LerFicha(ctx, m.pool, mi.TenantID, r.ContatoID)
	if err != nil {
		return "", false, err
	}
	var b strings.Builder
	textoDoNo(&b, doc)
	return tarjarMolde(b.String(), ficha.Nome), true, nil
}

// tarjarMolde troca o cliente do molde, os terceiros e o que os padrões pegam por [PARTE DO MOLDE].
func tarjarMolde(texto, cliente string) string {
	return reMarcador.ReplaceAllString(novoAnonimizadorSigiloso(cliente).tarjar(texto), parteDoMolde)
}

// textoDoNo achata o documento do TipTap em texto, um bloco por linha.
func textoDoNo(b *strings.Builder, n No) {
	b.WriteString(n.Text)
	for _, c := range n.Content {
		textoDoNo(b, c)
	}
	if n.Type != "text" && n.Type != "doc" && len(n.Content) > 0 {
		b.WriteByte('\n')
	}
}
