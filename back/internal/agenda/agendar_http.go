package agenda

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const corpoMaxPublico = 4096

// rotasAgendar são as rotas do link de agendamento (spec 047, parte A); as públicas limitam por IP.
func (m *Modulo) rotasAgendar(v sessao.Validador) []rota.Rota {
	porIP := limite.Novo(30, time.Minute)
	publica := func(h http.HandlerFunc) http.HandlerFunc { return sessao.LimitarPorIP(porIP, h) }
	p := func(papel sessao.Papel, porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, papel, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/publico/agendar/{token}", Handler: publica(m.verLinkAgendamento)},
		{Metodo: http.MethodPost, Caminho: "/v1/publico/agendar/{token}", Handler: limitarCorpoPublico(publica(m.reservarAgendamento))},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/link-agendamento", Handler: limitarCorpo(p(sessao.Atendente, 60, m.gerarLinkAgendamento))},
		{Metodo: http.MethodGet, Caminho: "/v1/agenda/config", Handler: p(sessao.Atendente, 120, m.verConfigAgendamento)},
		{Metodo: http.MethodPut, Caminho: "/v1/agenda/config", Handler: limitarCorpoPublico(p(sessao.Admin, 30, m.salvarConfigAgendamento))},
	}
}

type horarioJSON struct {
	Inicio    time.Time `json:"inicio"`
	Fim       time.Time `json:"fim"`
	Dia       string    `json:"dia"`
	Hora      string    `json:"hora"`
	Rotulo    string    `json:"rotulo"`
	Preferido bool      `json:"preferido"`
}

func (m *Modulo) horarioJSON(h HorarioLink) horarioJSON {
	return horarioJSON{Inicio: h.Inicio, Fim: h.Fim, Dia: diaCurto(h.Inicio, m.fuso), Hora: h.Inicio.In(m.fuso).Format("15:04"),
		Rotulo: porExtenso(h.Inicio, m.fuso), Preferido: h.Preferido}
}

func (m *Modulo) verLinkAgendamento(w http.ResponseWriter, r *http.Request) {
	v, err := m.VerLink(r.Context(), r.PathValue("token"))
	if err != nil {
		falharAgendar(w, r, "ver link", err)
		return
	}
	corpo := struct {
		Situacao       string        `json:"situacao"`
		PrimeiroNome   string        `json:"primeiroNome"`
		NomeEscritorio string        `json:"nomeEscritorio"`
		Endereco       string        `json:"endereco"`
		MarcadoPara    *horarioJSON  `json:"marcadoPara,omitempty"`
		Horarios       []horarioJSON `json:"horarios"`
	}{Situacao: "livre", PrimeiroNome: v.PrimeiroNome, NomeEscritorio: v.NomeEscritorio, Endereco: v.Endereco, Horarios: []horarioJSON{}}
	if v.Usado {
		h := m.horarioJSON(*v.MarcadoPara)
		corpo.Situacao, corpo.MarcadoPara = "usado", &h
	}
	for _, h := range v.Horarios {
		corpo.Horarios = append(corpo.Horarios, m.horarioJSON(h))
	}
	responder(w, http.StatusOK, corpo)
}

func (m *Modulo) reservarAgendamento(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Inicio     time.Time `json:"inicio"`
		Modalidade string    `json:"modalidade"`
	}
	if !lerCorpoAte(w, r, corpoMaxPublico, &in) {
		return
	}
	if in.Inicio.IsZero() {
		sessao.Problema(w, http.StatusUnprocessableEntity, "inicio obrigatorio")
		return
	}
	res, err := m.Reservar(r.Context(), r.PathValue("token"), in.Inicio, in.Modalidade)
	if err != nil {
		falharAgendar(w, r, "reservar", err)
		return
	}
	responder(w, http.StatusCreated, struct {
		Horario    horarioJSON `json:"horario"`
		Modalidade string      `json:"modalidade"`
	}{m.horarioJSON(res.Horario), res.Modalidade})
}

func (m *Modulo) gerarLinkAgendamento(w http.ResponseWriter, r *http.Request) {
	id, ok := idDaRota(w, r)
	if !ok {
		return
	}
	var in struct {
		ConversaID pgtype.UUID `json:"conversaId"`
	}
	if r.ContentLength != 0 && !lerCorpo(w, r, &in) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	l, err := m.GerarLink(r.Context(), quem.TenantID, id, in.ConversaID, "usuario")
	if err != nil {
		falharAgendar(w, r, "gerar link", err)
		return
	}
	responder(w, http.StatusCreated, map[string]any{"url": l.URL, "expiraEm": l.ExpiraEm})
}

func (m *Modulo) verConfigAgendamento(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	c, err := m.VerConfigAgendamento(r.Context(), quem.TenantID)
	if err != nil {
		falharAgendar(w, r, "ver config", err)
		return
	}
	responder(w, http.StatusOK, c)
}

func (m *Modulo) salvarConfigAgendamento(w http.ResponseWriter, r *http.Request) {
	var in ConfigAgendamento
	if !lerCorpoAte(w, r, corpoMaxPublico, &in) {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	c, err := m.SalvarConfigAgendamento(r.Context(), quem.TenantID, quem.UsuarioID, in)
	if err != nil {
		falharAgendar(w, r, "salvar config", err)
		return
	}
	responder(w, http.StatusOK, c)
}

// falharAgendar: o title é o código público da spec (link_invalido, expirado, ja_usado, horario_ocupado).
func falharAgendar(w http.ResponseWriter, r *http.Request, onde string, err error) {
	switch {
	case errors.Is(err, ErrLinkInvalido):
		sessao.Problema(w, http.StatusNotFound, "link_invalido")
	case errors.Is(err, ErrLinkExpirado):
		sessao.Problema(w, http.StatusGone, "expirado")
	case errors.Is(err, ErrLinkUsado):
		sessao.Problema(w, http.StatusConflict, "ja_usado")
	case errors.Is(err, ErrHorarioOcupado):
		sessao.Problema(w, http.StatusConflict, "horario_ocupado")
	case errors.Is(err, ErrSemEndereco):
		sessao.Problema(w, http.StatusConflict, "sem_endereco")
	case errors.Is(err, ErrModalidade), errors.Is(err, ErrConfigInvalida):
		sessao.Problema(w, http.StatusUnprocessableEntity, "dado invalido")
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "nao encontrado")
	default:
		slog.ErrorContext(r.Context(), "agenda: agendar "+onde, "erro", err)
		sessao.Problema(w, http.StatusInternalServerError, "erro interno")
	}
}

// lerCorpoAte decodifica até teto bytes; 413 para corpo grande, 400 para JSON inválido.
func lerCorpoAte(w http.ResponseWriter, r *http.Request, teto int64, destino any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, teto)).Decode(destino)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return false
	}
	if err != nil {
		sessao.Problema(w, http.StatusBadRequest, "corpo invalido")
		return false
	}
	return true
}

// limitarCorpoPublico dá 413 antes da sessão e do JSON para corpo acima de 4 KB.
func limitarCorpoPublico(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > corpoMaxPublico {
			sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
			return
		}
		h(w, r)
	}
}
