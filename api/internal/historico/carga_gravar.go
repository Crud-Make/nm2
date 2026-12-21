package historico

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func paramsFotografia(quem sessao.Identidade, e Envio, r Relatorio, inventario []byte) db.CriarFotografiaParams {
	return db.CriarFotografiaParams{
		TenantID: quem.TenantID, Fonte: fonteClickUp, Entidade: entidadeTarefa, NomeArquivo: e.NomeArquivo,
		DriveArquivoID: pgtype.Text{String: e.DriveID, Valid: e.DriveID != ""},
		Md5:            e.Esperado.MD5, Sha256: e.Esperado.SHA256, TamanhoBytes: int64(len(e.Arquivo)),
		Linhas: int32(r.Linhas), IdsDistintos: int32(r.IDsDistintos), //nolint:gosec // até 32 MB de linhas: cabe em int32
		Inventario: inventario, CarregadaPor: quem.UsuarioID, ChaveIdempotencia: e.ChaveIdempotencia,
	}
}

// gravarRegistros insere a cópia sanitizada e as permissões derivadas, na transação da fotografia.
func gravarRegistros(ctx context.Context, q *db.Queries, foto, tenant pgtype.UUID, regs []registro, mapa map[string]TarefaDoMapa) error {
	linhas := make([]db.InserirRegistrosHistoricosParams, len(regs))
	for i, r := range regs {
		linhas[i] = paramsRegistro(tenant, foto, r)
	}
	if _, err := q.InserirRegistrosHistoricos(ctx, linhas); err != nil {
		return fmt.Errorf("inserir registros: %w", err)
	}
	if _, err := q.InserirPermissoesHistoricas(ctx, derivarPermissoes(tenant, foto, regs, mapa)); err != nil {
		return fmt.Errorf("inserir permissões: %w", err)
	}
	return nil
}

func paramsRegistro(tenant, foto pgtype.UUID, r registro) db.InserirRegistrosHistoricosParams {
	return db.InserirRegistrosHistoricosParams{
		TenantID: tenant, FotografiaID: foto, IDExterno: r.idExterno, Linha: int32(r.linha), //nolint:gosec // número de linha cabe
		Dados: r.dados, HmacLinhaOriginal: r.hmacOriginal, ChaveHmacVersao: versaoChaveHMAC, HashLinha: r.hashLinha,
		CamposSanitizados: naoNulo(r.camposSanitizados), CamposAusentes: naoNulo(r.ausentes), ARevisar: r.aRevisar,
		Titulo: txt(r.titulo), Espaco: txt(r.espaco), Pasta: txt(r.pasta), Lista: txt(r.lista),
		StatusHistorico: txt(r.status), PrioridadeHistorica: txt(r.prioridade),
		InicioTexto: txt(r.inicioTexto), InicioEm: instante(r.inicioEm), PrazoTexto: txt(r.prazoTexto), PrazoEm: instante(r.prazoEm),
		ArquivadaHistorico: txt(r.arquivada), MetadadosParciais: r.metadados, LinkOriginal: txt(r.link),
		FonteOrigem: txt(r.fonte), ValidacaoOperacional: txt(r.validacao), Responsaveis: r.responsaveis,
	}
}

func txt(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func instante(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func naoNulo(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// fotografiaRejeitada preenche o campo obrigatório do relatório 422: o que foi calculado, sem id (nada gravou).
func fotografiaRejeitada(e Envio, r Relatorio) Fotografia {
	md, sha := hashes(e.Arquivo)
	return Fotografia{
		ID: "00000000-0000-0000-0000-000000000000", SHA256: sha, MD5: md, Estado: "rejeitada", Fonte: fonteClickUp,
		Entidade: entidadeTarefa, NomeArquivo: e.NomeArquivo, TamanhoBytes: int64(len(e.Arquivo)), Linhas: r.Linhas,
		IDsDistintos: r.IDsDistintos, CriadaEm: time.Now(), DriveArquivoID: textoOuNil(pgtype.Text{String: e.DriveID, Valid: e.DriveID != ""}),
	}
}

// relatorioDe remonta o relatório gravado no inventário com a fotografia atual.
func relatorioDe(f db.FotografiaHistorica) (Relatorio, error) {
	var r Relatorio
	if err := json.Unmarshal(f.Inventario, &r); err != nil {
		return Relatorio{}, fmt.Errorf("ler inventário: %w", err)
	}
	r.Fotografia = deFotografia(f)
	if r.Problemas == nil {
		r.Problemas = []Problema{}
	}
	return r, nil
}

func deFotografia(f db.FotografiaHistorica) Fotografia {
	return Fotografia{
		ID: f.ID.String(), SHA256: f.Sha256, DriveArquivoID: textoOuNil(f.DriveArquivoID), Estado: f.Estado,
		Referencia: f.Referencia, Fonte: f.Fonte, Entidade: f.Entidade, NomeArquivo: f.NomeArquivo, MD5: f.Md5,
		TamanhoBytes: f.TamanhoBytes, Linhas: int(f.Linhas), IDsDistintos: int(f.IdsDistintos), Motivo: textoOuNil(f.Motivo),
		CarregadaPor: uuidOuNil(f.CarregadaPor), ValidadaPor: uuidOuNil(f.ValidadaPor), CriadaEm: f.CarregadaEm.Time,
		ValidadaEm: instanteOuNil(f.ValidadaEm), carregadaPorID: f.CarregadaPor, validadaPorID: f.ValidadaPor,
	}
}

func textoOuNil(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func uuidOuNil(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	s := u.String()
	return &s
}

func instanteOuNil(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}
