package producao

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

type corpoGerar struct {
	ModeloID   string `json:"modeloId"`
	ClienteID  string `json:"clienteId"`
	ProcessoID string `json:"processoId"`
	// MovimentacaoID é a origem do "Fazer peça"; PreencherQualificacao ausente = true (cenários 25 e 26).
	MovimentacaoID string `json:"movimentacaoId"`
	// AudienciaID liga o documento à audiência e preenche o rol de testemunhas (spec 033, cenário 27).
	AudienciaID           string `json:"audienciaId"`
	PreencherQualificacao *bool  `json:"preencherQualificacao"`
}

// pedidoDoCorpo lê a Idempotency-Key e o corpo; false = já respondeu 400 ou 413.
func pedidoDoCorpo(w http.ResponseWriter, r *http.Request) (Pedido, bool) {
	var p Pedido
	if chave := r.Header.Get("Idempotency-Key"); chave != "" {
		var u pgtype.UUID
		if u.Scan(chave) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key inválida")
			return p, false
		}
		p.ChaveIdempotencia = u.String()
	}
	var c corpoGerar
	if err := lerCorpo(r, &c); err != nil {
		recusarCorpo(w, err)
		return p, false
	}
	if p.ModeloID.Scan(c.ModeloID) != nil || !uuidOpcional(c.ClienteID, &p.ClienteID) ||
		!uuidOpcional(c.ProcessoID, &p.ProcessoID) || !uuidOpcional(c.MovimentacaoID, &p.MovimentacaoID) ||
		!uuidOpcional(c.AudienciaID, &p.AudienciaID) {
		sessao.Problema(w, http.StatusBadRequest, "Dados inválidos")
		return p, false
	}
	p.PreencherQualificacao = c.PreencherQualificacao == nil || *c.PreencherQualificacao
	return p, true
}

func gerarDocumentoHTTP(b Banco, nomes Nomes) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := pedidoDoCorpo(w, r)
		if !ok {
			return
		}
		quem := identidade(r)
		p.AutorID = quem.UsuarioID
		d, err := GerarDocumento(r.Context(), b, nomes, quem.TenantID, p)
		switch {
		case errors.Is(err, ErrNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Modelo não encontrado")
		case errors.Is(err, ErrClienteNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Cliente não encontrado")
		case errors.Is(err, ErrProcessoNaoEncontrado):
			sessao.Problema(w, http.StatusNotFound, "Processo não encontrado")
		case errors.Is(err, ErrMovimentacaoNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, "Movimentação não encontrada")
		case errors.Is(err, ErrAudienciaNaoEncontrada):
			sessao.Problema(w, http.StatusNotFound, "Audiência não encontrada")
		case err != nil:
			falhar(w, r, "gerar documento", err)
		default:
			responder(w, http.StatusCreated, d)
		}
	}
}
