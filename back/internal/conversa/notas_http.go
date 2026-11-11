package conversa

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/conversa/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// corpoMaxNota é o x-limites corpo-max do POST /notas.
const corpoMaxNota = 8192

type notaJSON struct {
	ID       string     `json:"id"`
	Texto    string     `json:"texto"`
	Autor    *autorJSON `json:"autor,omitempty"`
	Origem   string     `json:"origem,omitempty"`
	CriadaEm time.Time  `json:"criadaEm"`
}

type autorJSON struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

func (n Nota) paraJSON(nomes map[pgtype.UUID]string) notaJSON {
	j := notaJSON{ID: n.ID.String(), Texto: n.Texto, CriadaEm: n.CriadaEm, Origem: n.Origem}
	if n.AutorID.Valid {
		j.Autor = &autorJSON{ID: n.AutorID.String(), Nome: nomes[n.AutorID]}
	}
	return j
}

// listarNotas é o GET /v1/conversas/{id}/notas.
func (m *Modulo) listarNotas(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	tenant, _ := sessao.TenantID(r.Context())
	notas, err := ListarNotas(r.Context(), m.pool, tenant, id)
	if errors.Is(err, ErrNaoEncontrada) {
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
		return
	}
	if err != nil {
		falhar(w, r, "listar notas", err)
		return
	}
	autores := make([]pgtype.UUID, 0, len(notas))
	for _, n := range notas {
		if n.AutorID.Valid {
			autores = append(autores, n.AutorID)
		}
	}
	nomes, err := m.nomesDe(r.Context(), tenant, autores...)
	if err != nil {
		falhar(w, r, "nomes dos autores", err)
		return
	}
	itens := make([]notaJSON, len(notas))
	for i, n := range notas {
		itens[i] = n.paraJSON(nomes)
	}
	responder(w, http.StatusOK, map[string][]notaJSON{"itens": itens})
}

// criarNota é o POST /v1/conversas/{id}/notas: confere a conversa antes de ler o corpo.
func (m *Modulo) criarNota(w http.ResponseWriter, r *http.Request) {
	id, ok := conversaDaRota(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	if err := conferirConversa(r.Context(), db.New(m.pool), quem.TenantID, id); err != nil {
		m.recusarNota(w, r, err)
		return
	}
	var corpo struct {
		Texto string `json:"texto"`
	}
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, corpoMaxNota)).Decode(&corpo)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "corpo grande demais")
		return
	}
	if err != nil || strings.TrimSpace(corpo.Texto) == "" {
		sessao.Problema(w, http.StatusBadRequest, "texto invalido")
		return
	}
	var nota Nota
	err = pgx.BeginFunc(r.Context(), m.pool, func(tx pgx.Tx) (e error) {
		nota, e = CriarNota(r.Context(), tx, quem.TenantID, id, quem.UsuarioID, corpo.Texto)
		return e
	})
	if err != nil {
		m.recusarNota(w, r, err)
		return
	}
	nomes, err := m.nomesDe(r.Context(), quem.TenantID, quem.UsuarioID)
	if err != nil {
		falhar(w, r, "nome do autor", err)
		return
	}
	responder(w, http.StatusCreated, nota.paraJSON(nomes))
}

func (m *Modulo) recusarNota(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, "conversa nao encontrada")
	case errors.Is(err, ErrNotaInvalida):
		sessao.Problema(w, http.StatusBadRequest, "texto invalido")
	default:
		falhar(w, r, "nota", err)
	}
}
