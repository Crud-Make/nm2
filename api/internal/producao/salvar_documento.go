package producao

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao/internal/db"
)

// EventoDocumentoFinalizado sai quando o documento passa de rascunho a finalizado, só com ids.
const EventoDocumentoFinalizado = "documento_producao.finalizado.v1"

// EventoDocumentoProtocolado sai quando a peça passa a protocolada (decisão de 05/11 na spec 034), só com ids.
const EventoDocumentoProtocolado = "documento_producao.protocolado.v1"

const statusProtocolada = "protocolada"

var statusDocumento = map[string]bool{"rascunho": true, "finalizado": true, statusProtocolada: true}

// Edicao é o que o editor salva; Versao é a que a tela abriu.
type Edicao struct {
	Nome, Conteudo, Status string
	Versao                 int32
}

// SalvarDocumento grava se ninguém salvou antes; versão velha = ErrVersaoVelha (spec 034, cenários 8 e 34).
// Finalizado continua editável: o status é só marcação. Protocolada vem só de finalizado (ou já protocolada) e grava
// a data da transição (decisão de 05/11 na spec 034).
func SalvarDocumento(ctx context.Context, b Banco, tenantID, id pgtype.UUID, e Edicao) (Documento, error) {
	antes, err := VerDocumento(ctx, b, tenantID, id)
	if err != nil {
		return Documento{}, err
	}
	if e.Status == statusProtocolada && antes.Status == "rascunho" {
		return Documento{}, ErrProtocolarSemFinalizar
	}
	_, err = db.New(b).SalvarDocumento(ctx, db.SalvarDocumentoParams{
		TenantID: tenantID, ID: id, Nome: e.Nome, Conteudo: e.Conteudo, Status: e.Status, Versao: e.Versao,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Documento{}, ErrVersaoVelha
	}
	if err != nil {
		return Documento{}, fmt.Errorf("salvar documento: %w", err)
	}
	evento := map[string]string{"finalizado": EventoDocumentoFinalizado, statusProtocolada: EventoDocumentoProtocolado}[e.Status]
	if antes.Status != e.Status && evento != "" {
		slog.InfoContext(ctx, evento, "tenant_id", tenantID.String(), "documento_id", id.String())
	}
	return VerDocumento(ctx, b, tenantID, id)
}

type corpoSalvar struct {
	Nome     string `json:"nome"`
	Conteudo string `json:"conteudo"`
	Status   string `json:"status"`
	Versao   int32  `json:"versao"`
}

// edicao confere o corpo: tamanho e versão são 400; nome vazio e status fora da lista, 422 com o campo.
func (c corpoSalvar) edicao() (Edicao, int, string) {
	e := Edicao{Nome: strings.TrimSpace(c.Nome), Conteudo: c.Conteudo, Status: c.Status, Versao: c.Versao}
	switch {
	case c.Versao < 1 || utf8.RuneCountInString(c.Nome) > 160 || utf8.RuneCountInString(c.Conteudo) > 200000:
		return e, http.StatusBadRequest, "Dados inválidos"
	case e.Nome == "":
		return e, http.StatusUnprocessableEntity, tituloNomeVazio
	case !statusDocumento[e.Status]:
		return e, http.StatusUnprocessableEntity, "Status inválido: use rascunho, finalizado ou protocolada"
	}
	return e, 0, ""
}

func salvarDocumentoHTTP(b Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r)
		if !ok {
			return
		}
		var c corpoSalvar
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		e, status, titulo := c.edicao()
		if status != 0 {
			sessao.Problema(w, status, titulo)
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		d, err := SalvarDocumento(r.Context(), b, tenant, id, e)
		switch {
		case errors.Is(err, ErrNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Documento não encontrado")
		case errors.Is(err, ErrVersaoVelha):
			sessao.Problema(w, http.StatusConflict, "O documento mudou, recarregue")
		case errors.Is(err, ErrProtocolarSemFinalizar):
			sessao.Problema(w, http.StatusUnprocessableEntity, "Finalize a peça antes de protocolar")
		case err != nil:
			falhar(w, r, "salvar documento", err)
		default:
			responder(w, http.StatusOK, d)
		}
	}
}
