package conhecimento

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// maxTrechosDeDocumento é o teto de trechos (até 1500 caracteres cada) que os documentos inteiros somam numa busca, e
// o maior documento que entra inteiro; acima disso o Caco lê com ler_documento.
const maxTrechosDeDocumento = 24

// BuscarComDocumentos é a busca do Caco da equipe em texto: a BuscarDoCliente em todas as fontes e, no lugar do acerto
// solto, o documento pequeno inteiro e na ordem. Pergunta ampla ("cada um da equipe") tem a resposta espalhada por
// seções que não cabem no limite da busca. Com ComReformulacao no ctx, busca também pelas reformulações.
func (s *Servico) BuscarComDocumentos(ctx context.Context, tenant, cliente pgtype.UUID, pergunta string, limite int) (Resultado, error) {
	res, b, err := s.buscar(ctx, tenant, cliente, "", pergunta, limite, true) // a consulta é gravada abaixo, já com as reformulações
	if err != nil {
		return res, err
	}
	acertos, inteiro := s.ampliarReformulada(ctx, b, res, math.MaxInt)
	s.registrar(ctx, tenant, b.agente, acertos, b.fonteDe)
	return s.comSituacao(ctx, b, inteiro)
}

// ampliar troca os acertos pelo documento pequeno inteiro enquanto a soma couber em teto caracteres.
func (s *Servico) ampliar(ctx context.Context, b *busca, res Resultado, teto int) Resultado {
	if b.vetor == "" || len(res.Itens) == 0 { // sem vetor: modo ID, que já traz a tarefa inteira, ou só por palavra
		return res
	}
	ids := make([]pgtype.UUID, 0, len(res.Itens))
	for _, t := range res.Itens {
		ids = append(ids, b.fonteDe[t.Fonte])
	}
	docs, err := s.documentosInteiros(ctx, b, ids)
	if err != nil { // os acertos da busca continuam valendo sozinhos
		slog.WarnContext(ctx, "conhecimento: ampliar documentos", "tenant_id", b.tenant.String(), "erro", err)
		return res
	}
	soQueCabem(res.Itens, docs, teto)
	res.Itens = comDocumentos(res.Itens, docs)
	return res
}

// documentosInteiros lê, com o mesmo filtro de acesso da busca, os trechos dos documentos pequenos, por nome da fonte.
func (s *Servico) documentosInteiros(ctx context.Context, b *busca, fontes []pgtype.UUID) (map[string][]Trecho, error) {
	linhas, err := db.New(s.pool).LerDocumentosPequenos(ctx, db.LerDocumentosPequenosParams{TenantID: b.tenant, FonteIds: fontes,
		Embedding: b.vetor, ModeloEmbedding: embedding.Modelo, MaxTrechos: maxTrechosDeDocumento,
		AgenteID: b.agente, ClienteID: b.cliente, Direcao: b.direcao, Areas: b.areas})
	if err != nil {
		return nil, fmt.Errorf("ler documentos inteiros: %w", err)
	}
	docs := map[string][]Trecho{}
	for _, l := range linhas {
		docs[l.FonteNome] = append(docs[l.FonteNome], Trecho{Conteudo: l.Conteudo, Nota: float64(l.Nota), Fonte: l.FonteNome})
	}
	return docs, nil
}

// comDocumentos põe o documento inteiro na posição do primeiro acerto dele, enquanto couber no teto; o acerto de
// documento que não coube fica como veio.
func comDocumentos(itens []Trecho, docs map[string][]Trecho) []Trecho {
	saida, resta := make([]Trecho, 0, len(itens)+maxTrechosDeDocumento), maxTrechosDeDocumento
	for _, t := range itens {
		if d := docs[t.Fonte]; !t.Mencao && len(d) <= resta {
			saida, resta = append(saida, d...), resta-len(d)
			delete(docs, t.Fonte)
		}
		saida = append(saida, t)
	}
	return semRepetir(saida)
}

// soQueCabem tira de docs, na ordem dos acertos, o documento inteiro que levaria a soma acima do teto: o acerto da busca
// nunca sai para um documento entrar.
func soQueCabem(itens []Trecho, docs map[string][]Trecho, teto int) {
	dosAcertos, soma := map[string]int{}, 0
	for _, t := range itens {
		n := utf8.RuneCountInString(t.Conteudo)
		dosAcertos[t.Fonte] += n
		soma += n
	}
	vistas := map[string]bool{}
	for _, t := range itens {
		if vistas[t.Fonte] {
			continue
		}
		vistas[t.Fonte] = true
		extra := -dosAcertos[t.Fonte]
		for _, d := range docs[t.Fonte] {
			extra += utf8.RuneCountInString(d.Conteudo)
		}
		if soma+extra > teto {
			delete(docs, t.Fonte)
		} else if len(docs[t.Fonte]) > 0 {
			soma += extra
		}
	}
}
