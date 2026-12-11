package minutas

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	corpoMaxDriveExportar = 256
	formatoDrive          = "drive"
)

// errSigiloNaoConfirmado: minuta sigilosa só sai para o Drive com confirmação explícita (spec 019 item 15, 066-I).
var errSigiloNaoConfirmado = errors.New("minuta sigilosa sem confirmação")

// ExportarDrive envia o .docx da versão atual (o mesmo do download) para o Drive da pessoa e registra a exportação.
func (d *Drive) ExportarDrive(ctx context.Context, q Quem, id pgtype.UUID, confirmarSigilo bool) (drive.Arquivo, error) {
	mi, arquivo, comTimbrado, err := d.m.docxDaVersao(ctx, q, id)
	if err != nil {
		return drive.Arquivo{}, err
	}
	if mi.Sigilosa && !confirmarSigilo {
		return drive.Arquivo{}, errSigiloNaoConfirmado
	}
	s, err := d.sessaoDrive(ctx, q)
	if err != nil {
		return drive.Arquivo{}, err
	}
	ctx2, cancelar := context.WithTimeout(ctx, prazoDrive)
	enviado, err := s.Enviar(ctx2, "minuta-"+id.String()+".docx", arquivo)
	cancelar()
	if err != nil {
		return drive.Arquivo{}, err
	}
	return enviado, d.m.registrarExportacao(ctx, q.TenantID, id, mi, formatoDrive, comTimbrado)
}

// exportarDrive é o POST /v1/minutas/{id}/drive.
func (d *Drive) exportarDrive(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var c struct {
		ConfirmarSigilo bool `json:"confirmarSigilo"`
	}
	if !lerJSONEstrito(w, r, &c) {
		return
	}
	a, err := d.ExportarDrive(r.Context(), quemDe(r), id, c.ConfirmarSigilo)
	switch {
	case errors.Is(err, errSigiloNaoConfirmado):
		sessao.Problema(w, http.StatusConflict, "minuta sigilosa: confirme o envio ao drive")
	case errors.Is(err, ErrModeloSumiu), errors.Is(err, errDocxNaoAbre):
		responderExportacao(w, r, "exportar para o drive", err)
	case err != nil:
		responderDrive(w, r, "exportar para o drive", err)
	default:
		escreverJSONArquivos(w, http.StatusCreated, map[string]string{"id": a.ID, "nome": a.Nome, "link": a.Link})
	}
}
