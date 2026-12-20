package historico

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

func (m *Modulo) listarRevisaoHTTP(w http.ResponseWriter, r *http.Request) {
	foto, tamanho, ok := permPagina(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	q := r.URL.Query()
	p, err := m.ListarRevisao(r.Context(), quem, foto, q.Get("situacao"), q.Get("cursor"), tamanho)
	ids := make([]string, 0, len(p.Itens))
	for _, it := range p.Itens {
		ids = append(ids, it.IDExterno)
	}
	m.permAuditar(r, quem, Auditoria{Ferramenta: "listar_registros_em_revisao", FotografiaID: foto, Itens: len(p.Itens),
		Fontes: ids, Parametros: permParametros(map[string]any{"situacao": q.Get("situacao"), "tamanho": tamanho})}, err)
	permResponder(w, r, "listar registros em revisão", p, err)
}

// revisarHTTP grava a decisão. O motivo é texto livre e pode ter dado pessoal: fica só na tabela da revisão, nunca na
// auditoria nem no log; a auditoria leva a decisão e as quantidades.
func (m *Modulo) revisarHTTP(w http.ResponseWriter, r *http.Request) {
	foto, _, ok := permPagina(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	var p PedidoRevisao
	if !m.fotografiaAntesDoCorpo(w, r, quem, foto, "revisar_registros_historicos") || !lerCorpoComChave(w, r, &p) {
		return
	}
	res, err := m.Revisar(r.Context(), quem, foto, p)
	m.permAuditar(r, quem, Auditoria{Ferramenta: "revisar_registros_historicos", FotografiaID: foto,
		Itens: int(res.Revisados), Parametros: permParametros(map[string]any{"decisao": p.Decisao,
			"pedidos": len(p.IDsExternos), "revisados": res.Revisados, "ignorados": res.ignorados,
			"versaoLida": p.VersaoPermissoes, "versaoNova": res.VersaoPermissoes})}, err)
	permResponder(w, r, "revisar registros do histórico", res, err)
}

// fotografiaAntesDoCorpo responde 404 (e audita a negada) para fotografia de outro escritório antes de ler o corpo,
// para que a resposta não dependa do corpo enviado. A transação confere de novo.
func (m *Modulo) fotografiaAntesDoCorpo(w http.ResponseWriter, r *http.Request, quem sessao.Identidade, foto pgtype.UUID, ferramenta string) bool {
	err := fotografiaDoAdmin(r.Context(), db.New(m.pool), quem, foto)
	if err == nil {
		return true
	}
	m.permAuditar(r, quem, Auditoria{Ferramenta: ferramenta, FotografiaID: foto}, err)
	permResponder(w, r, "conferir fotografia", nil, err)
	return false
}

// lerCorpoComChave confere a Idempotency-Key (UUID, se vier) e lê o JSON sem campo desconhecido nem sobra; corpo acima
// do limite é 413, o resto 400. Erro já respondido.
func lerCorpoComChave(w http.ResponseWriter, r *http.Request, dst any) bool {
	var chave pgtype.UUID
	if h := r.Header.Get("Idempotency-Key"); h != "" && chave.Scan(h) != nil {
		sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key deve ser um UUID")
		return false
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err := dec.Decode(dst)
	if err == nil && dec.More() {
		err = errors.New("sobra depois do JSON")
	}
	var grande *http.MaxBytesError
	switch {
	case errors.As(err, &grande):
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	case err != nil:
		sessao.Problema(w, http.StatusBadRequest, "corpo inválido")
		return false
	}
	return true
}
