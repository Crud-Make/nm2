package minutas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

const (
	tipoEstilo = "estilo"
	// MinimoEstilo é quantas peças prontas o advogado precisa para a geração usar o estilo dele (spec 019).
	MinimoEstilo = 3
)

// envioEstilo: peça antiga do advogado em .docx ou PDF até 20 MB.
var envioEstilo = envioArquivo{maximo: 20 << 20, aceitos: []string{mimeDOCX, mimePDF}, rotulo: ".docx ou PDF"}

// verEstilo é o GET /v1/estilo: só as peças do usuário da sessão.
func (a *Arquivos) verEstilo(w http.ResponseWriter, r *http.Request) {
	quem, _ := sessao.Ler(r.Context())
	linhas, err := db.New(a.pool).ListarEstilo(r.Context(), db.ListarEstiloParams{TenantID: quem.TenantID, CriadoPor: quem.UsuarioID})
	if err != nil {
		erroInternoArquivo(w, r, "listar estilo", err)
		return
	}
	pecas, prontas := make([]arquivoJSON, 0, len(linhas)), 0
	for _, l := range linhas {
		pecas = append(pecas, paraJSON(l))
		if l.Estado == arqPronto {
			prontas++
		}
	}
	escreverJSONArquivos(w, http.StatusOK, map[string]any{"ativo": prontas >= MinimoEstilo, "minimo": MinimoEstilo, "pecas": pecas})
}

// enviarEstilo é o POST /v1/estilo (multipart: arquivo); o mesmo arquivo de novo devolve a mesma peça.
func (a *Arquivos) enviarEstilo(fila *river.Client[pgx.Tx]) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		rec, ok := a.receberArquivo(w, r, quem.TenantID.String(), envioEstilo)
		if !ok {
			return
		}
		arq, err := a.guardarEstilo(r.Context(), fila, db.CriarPecaEstiloParams{
			TenantID: quem.TenantID, NomeArquivo: rec.nome, Mime: rec.mime,
			Tamanho: rec.temp.tamanho, Sha256: rec.temp.soma, CriadoPor: quem.UsuarioID,
		}, rec.temp)
		if err != nil {
			erroInternoArquivo(w, r, "guardar peça de estilo", err)
			return
		}
		escreverJSONArquivos(w, http.StatusCreated, paraJSON(arq))
	}
}

// tirarEstilo é o DELETE /v1/estilo/{id}: apaga a linha e o arquivo; a de outro usuário, de outro tenant ou já
// tirada dá 404 (a linha some, então não há como distinguir sem vazar a de outro advogado).
func (a *Arquivos) tirarEstilo(w http.ResponseWriter, r *http.Request) {
	id, ok := idDoCaminho(w, r)
	if !ok {
		return
	}
	quem, _ := sessao.Ler(r.Context())
	q := db.New(a.pool)
	_, err := q.ApagarEstilo(r.Context(), db.ApagarEstiloParams{TenantID: quem.TenantID, ID: id, CriadoPor: quem.UsuarioID})
	if errors.Is(err, pgx.ErrNoRows) {
		sessao.Problema(w, http.StatusNotFound, "nao encontrado") // de outro advogado, outro tenant ou já tirada
		return
	}
	if err != nil {
		erroInternoArquivo(w, r, "tirar peça de estilo", err)
		return
	}
	// A linha já saiu: o arquivo que sobrar no disco não é lido por ninguém.
	a.disco.descartar(temporario{pasta: path.Join(quem.TenantID.String(), "minutas"), nome: id.String()})
	w.WriteHeader(http.StatusNoContent)
}

// guardarEstilo grava a peça, dá o nome final ao arquivo e enfileira a extração na mesma transação; o mesmo arquivo
// do mesmo advogado devolve a peça que já existe.
func (a *Arquivos) guardarEstilo(ctx context.Context, fila *river.Client[pgx.Tx], p db.CriarPecaEstiloParams, t temporario) (db.ArquivoMinuta, error) {
	var arq db.ArquivoMinuta
	var fixado bool
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		var err error
		if arq, err = db.New(tx).CriarPecaEstilo(ctx, p); err != nil {
			return fmt.Errorf("gravar peça de estilo: %w", err)
		}
		fixado, err = a.fixarEEnfileirar(ctx, tx, fila, arq, t)
		return err
	})
	a.desfazerFixado(ctx, fixado, arq, err)
	a.disco.descartar(t) // depois do fixar já não existe; no repetido ou na falha, sobra e sai aqui
	return arq, err
}
