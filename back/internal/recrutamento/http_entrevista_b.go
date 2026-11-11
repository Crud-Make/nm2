package recrutamento

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/recrutamento/internal/db"
)

// Corpos máximos do x-limites (spec 048 parte b): 200 KB de texto mais o envelope JSON.
const (
	transcricaoMaxima = 204800
	corpoTranscricao  = 212992
)

// Entrevista é o schema Entrevista do contrato.
type Entrevista struct {
	ID                string               `json:"id"`
	CandidatoID       string               `json:"candidatoId"`
	Inicio            time.Time            `json:"inicio"`
	Fim               time.Time            `json:"fim"`
	InicioPorExtenso  string               `json:"inicioPorExtenso,omitempty"`
	LinkReuniao       string               `json:"linkReuniao"`
	TarefaID          string               `json:"tarefaId,omitempty"`
	TemTranscricao    bool                 `json:"temTranscricao"`
	SituacaoAvaliacao string               `json:"situacaoAvaliacao"`
	Avaliacao         *AvaliacaoEntrevista `json:"avaliacao,omitempty"`
	Convite           *Convite             `json:"convite,omitempty"`
	CriadoEm          time.Time            `json:"criadoEm"`
}

// AvaliacaoEntrevista é a sugestão da IA (regra 6); a pessoa decide.
type AvaliacaoEntrevista struct {
	NotaGeral               float64  `json:"notaGeral"`
	Comunicacao             float64  `json:"comunicacao"`
	ConhecimentoTecnico     float64  `json:"conhecimentoTecnico"`
	Postura                 float64  `json:"postura"`
	AdequacaoVaga           float64  `json:"adequacaoVaga"`
	PontosFortes            []string `json:"pontosFortes"`
	PontosFracos            []string `json:"pontosFracos"`
	Recomendacao            string   `json:"recomendacao"`
	Resumo                  string   `json:"resumo"`
	PerguntasNaoRespondidas []string `json:"perguntasNaoRespondidas"`
}

// Convite é o ConviteEntrevista do contrato; quem preenche é a parte c.
type Convite struct {
	Situacao  string     `json:"situacao"`
	Motivo    string     `json:"motivo,omitempty"`
	EnviadoEm *time.Time `json:"enviadoEm,omitempty"`
}

// paraEntrevista não traz o convite: a parte c o preenche. dataPorExtenso é da parte c (data_extenso.go).
func paraEntrevista(e db.Entrevista) Entrevista {
	v := Entrevista{
		ID: e.ID.String(), CandidatoID: e.CandidatoID.String(), Inicio: e.Inicio.Time, Fim: e.Fim.Time,
		InicioPorExtenso: dataPorExtenso(e.Inicio.Time), LinkReuniao: e.LinkReuniao,
		TemTranscricao: e.Transcricao.Valid, SituacaoAvaliacao: e.SituacaoAvaliacao, CriadoEm: e.CriadoEm.Time,
	}
	if e.TarefaID.Valid {
		v.TarefaID = e.TarefaID.String()
	}
	if len(e.Avaliacao) > 0 {
		var a AvaliacaoEntrevista
		if json.Unmarshal(e.Avaliacao, &a) == nil { // jsonb gravado pelo próprio módulo
			v.Avaliacao = &a
		}
	}
	return v
}

// rotasEntrevistaB são as rotas da parte b; rotas.go as junta às demais. A avaliação conta 20/h por tenant no caso de uso.
func (s *Servico) rotasEntrevistaB(v sessao.Validador) []rota.Rota {
	at := sessao.Atendente
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/entrevistas/{id}/transcricao",
			Handler: cortar(corpoTranscricao, sessao.Proteger(v, at, limite.Novo(30, time.Minute), s.gravarTranscricaoHTTP))},
		{Metodo: http.MethodPost, Caminho: "/v1/entrevistas/{id}/avaliacao",
			Handler: cortar(0, sessao.Proteger(v, at, limite.Novo(120, time.Minute), s.avaliarEntrevistaHTTP))},
	}
}

func (s *Servico) gravarTranscricaoHTTP(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	var in struct {
		Transcricao string `json:"transcricao"`
	}
	if !lerJSON(w, r, &in) {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	e, err := s.GravarTranscricao(r.Context(), tenant, id, in.Transcricao)
	if errors.Is(err, ErrConflito) {
		sessao.Problema(w, http.StatusConflict, "candidato nao esta agendado nem entrevistado")
		return
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusOK, e)
}

// avaliarEntrevistaHTTP deixa o id inválido chegar ao caso de uso: o limite do tenant conta antes do 404.
func (s *Servico) avaliarEntrevistaHTTP(w http.ResponseWriter, r *http.Request) {
	var id pgtype.UUID
	_ = id.Scan(r.PathValue("id")) // id inválido fica !Valid e vira 404 depois do limite
	tenant, _ := sessao.TenantID(r.Context())
	e, err := s.PedirAvaliacao(r.Context(), tenant, id)
	if espera, ok := errors.AsType[*ErrLimite](err); ok {
		sessao.Recusar(w, espera.Espera)
		return
	}
	if errors.Is(err, ErrConflito) {
		sessao.Problema(w, http.StatusConflict, "sem transcricao gravada")
		return
	}
	if err != nil {
		falhar(w, r, err)
		return
	}
	escrever(w, http.StatusAccepted, e)
}
