package producao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// EventoDocumentoGerado sai uma vez por documento novo, só com ids e a contagem de faltantes (sem dado pessoal).
const EventoDocumentoGerado = "documento_producao.gerado.v1"

// Pedido é o "Usar modelo": cliente, processo, movimentação e audiência são opcionais; ChaveIdempotencia vazia = sem
// repetição protegida. PreencherQualificacao false deixa a qualificação como [marcador] (spec 034, cenário 26).
type Pedido struct {
	ModeloID, ClienteID, ProcessoID pgtype.UUID
	MovimentacaoID, AudienciaID     pgtype.UUID
	AutorID                         pgtype.UUID
	ChaveIdempotencia               string
	PreencherQualificacao           bool
}

// GerarDocumento troca os marcadores pelo dado da pasta, sem IA, e grava em rascunho (spec 034, cenários 4 a 6).
func GerarDocumento(ctx context.Context, b Banco, nomes Nomes, tenantID pgtype.UUID, p Pedido) (Documento, error) {
	q := db.New(b)
	m, err := q.BuscarModelo(ctx, db.BuscarModeloParams{TenantID: tenantID, ID: p.ModeloID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Documento{}, ErrNaoEncontrado
	}
	if err != nil {
		return Documento{}, fmt.Errorf("buscar modelo: %w", err)
	}
	if err := conferirMovimentacao(ctx, b, tenantID, p); err != nil {
		return Documento{}, err
	}
	valores, err := valoresDaPasta(ctx, b, nomes, tenantID, p, time.Now())
	if err != nil {
		return Documento{}, err
	}
	if err := valoresDaAudiencia(ctx, b, tenantID, p.AudienciaID, valores); err != nil {
		return Documento{}, err
	}
	conteudo, faltando := Preencher(m.Conteudo, valores)
	d, err := q.GerarDocumento(ctx, db.GerarDocumentoParams{
		TenantID: tenantID, ModeloID: p.ModeloID, ClienteID: p.ClienteID, ProcessoID: p.ProcessoID,
		MovimentacaoID: p.MovimentacaoID, AudienciaID: p.AudienciaID, Conteudo: conteudo, AutorID: p.AutorID, ChaveIdempotencia: textoOuNulo(p.ChaveIdempotencia),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Documento{}, ErrNaoEncontrado // modelo apagado entre a leitura e a gravação
	}
	if err != nil {
		return Documento{}, fmt.Errorf("gerar documento: %w", err)
	}
	if d.Criado { // gravado: repetir a Idempotency-Key não emite de novo
		slog.InfoContext(ctx, EventoDocumentoGerado, "tenant_id", tenantID.String(), "documento_id", d.ID.String(),
			"modelo_id", p.ModeloID.String(), "marcadores_faltando", faltando)
	}
	doc := Documento{
		ID: d.ID.String(), ModeloID: idOuVazio(d.ModeloID), Tipo: d.Tipo, Nome: d.Nome, Conteudo: d.Conteudo,
		Status: d.Status, Versao: d.Versao, MovimentacaoID: idOuVazio(d.MovimentacaoID), MarcadoresFaltando: &faltando,
		AudienciaID: idOuVazio(d.AudienciaID), Categoria: d.Categoria, Origem: d.Origem,
		CriadoEm: d.CriadoEm.Time, AtualizadoEm: d.AtualizadoEm.Time,
	}
	ligacoes(&doc, d.ClienteID, textoOuNulo(valores["cliente_nome"]), d.ProcessoID, textoOuNulo(valores["processo_numero"]))
	return doc, autorDoDocumento(ctx, nomes, tenantID, &doc, d.AutorID)
}
