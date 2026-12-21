package calculo

import (
	"encoding/json"
	"log/slog"
	"mime"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// pedidoCalcular é o corpo de calcular; UUID nulo ou ausente fica inválido (sem vínculo).
type pedidoCalcular struct {
	Tipo          string          `json:"tipo"`
	Formulario    json.RawMessage `json:"formulario"`
	Observacoes   *string         `json:"observacoes"`
	AjustesDoCaco []motor.Ajuste  `json:"ajustesDoCaco"`
	ProcessoID    pgtype.UUID     `json:"processoId"`
	ClienteID     pgtype.UUID     `json:"clienteId"`
	RefazID       pgtype.UUID     `json:"refazId"`
	Origem        string          `json:"origem"`
}

// tiposHTTP é o listarTiposDeCalculo, com a marca de índices parados (cenário 39).
func tiposHTTP(s *Servico) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tipos, err := s.Tipos(r.Context())
		if err != nil {
			responderErroDoCalculo(w, r, err)
			return
		}
		parados, ultimo, err := s.estadoDosIndices(r.Context())
		if err != nil {
			responderErroDoCalculo(w, r, err)
			return
		}
		responderCom(w, http.StatusOK, "application/json",
			map[string]any{"itens": tipos, "indicesDesatualizados": parados, "ultimoMesDeIndices": ultimo})
	}
}

// calcularHTTP é o calcular: 201 com o cálculo gravado.
func calcularHTTP(s *Servico) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p pedidoCalcular
		if !lerCorpo(w, r, &p) {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		c, err := s.Calcular(r.Context(), quem, motor.Pedido{Tipo: p.Tipo, Formulario: p.Formulario, Observacoes: p.Observacoes,
			AjustesDoCaco: p.AjustesDoCaco, ProcessoID: p.ProcessoID, ClienteID: p.ClienteID, RefazID: p.RefazID, Origem: p.Origem})
		if err != nil {
			responderErroDoCalculo(w, r, err)
			return
		}
		responderCom(w, http.StatusCreated, "application/json", c)
	}
}

// obterCalculoHTTP é o obterCalculo; id que não é UUID é 404, como o de outro escritório.
func obterCalculoHTTP(s *Servico) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		c, err := s.Obter(r.Context(), quem, idDoCaminho(r))
		if err != nil {
			responderErroDoCalculo(w, r, err)
			return
		}
		responderCom(w, http.StatusOK, "application/json", c)
	}
}

// exportarCalculoHTTP é o exportarCalculo: o arquivo com Content-Disposition attachment (nome com acento em filename*).
func exportarCalculoHTTP(s *Servico) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		conteudo, nome, tipo, err := s.Arquivo(r.Context(), quem, idDoCaminho(r), r.URL.Query().Get("formato"))
		if err != nil {
			responderErroDoCalculo(w, r, err)
			return
		}
		w.Header().Set("Content-Type", tipo)
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": nome}))
		w.Header().Set("Content-Length", strconv.Itoa(len(conteudo)))
		if _, err := w.Write(conteudo); err != nil {
			slog.WarnContext(r.Context(), "calculo: escrever arquivo", "erro", err) // cliente que já foi embora
		}
	}
}

// anexarCalculoHTTP é o anexarCalculoAoProcesso; o cálculo é conferido antes do corpo, para o de outro escritório
// ser 404 com qualquer corpo.
func anexarCalculoHTTP(s *Servico) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var chave pgtype.UUID
		if k := r.Header.Get("Idempotency-Key"); k != "" && chave.Scan(k) != nil {
			sessao.Problema(w, http.StatusBadRequest, "Idempotency-Key deve ser UUID")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		id := idDoCaminho(r)
		if _, err := s.Obter(r.Context(), quem, id); err != nil {
			responderErroDoCalculo(w, r, err)
			return
		}
		var corpo struct {
			Formato string `json:"formato"`
		}
		if !lerCorpo(w, r, &corpo) {
			return
		}
		a, err := s.Anexar(r.Context(), quem, id, corpo.Formato, chave)
		if err != nil {
			responderErroDoCalculo(w, r, err)
			return
		}
		responderCom(w, http.StatusCreated, "application/json", a)
	}
}

// idDoCaminho lê o {id}; o que não é UUID volta inválido e o serviço responde ErrNaoEncontrado.
func idDoCaminho(r *http.Request) pgtype.UUID {
	var id pgtype.UUID
	if id.Scan(r.PathValue("id")) != nil {
		return pgtype.UUID{}
	}
	return id
}
