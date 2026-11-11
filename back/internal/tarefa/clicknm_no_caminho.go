package tarefa

import (
	"net/http"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// noVisivel acha o nó do {id} antes do corpo: o de outro tenant ou o privado sem acesso é 404, nunca 400 do corpo.
func noVisivel(w http.ResponseWriter, r *http.Request, b db.DBTX, tipo string) (pgtype.UUID, bool) {
	id, ok := noDoCaminho(w, r)
	if !ok {
		return id, false
	}
	quem, _ := sessao.Ler(r.Context())
	if _, err := carregarNo(r.Context(), db.New(b), quem, tipo, id); err != nil {
		falharClickNM(w, r, "achar "+tipo, err)
		return id, false
	}
	return id, true
}

// donoVisivel é o donoDoCaminho que também acha o nó antes do corpo.
func donoVisivel(w http.ResponseWriter, r *http.Request, b db.DBTX) (string, pgtype.UUID, bool) {
	tipo, id, ok := donoDoCaminho(w, r)
	if !ok {
		return tipo, id, false
	}
	id, ok = noVisivel(w, r, b, tipo)
	return tipo, id, ok
}
