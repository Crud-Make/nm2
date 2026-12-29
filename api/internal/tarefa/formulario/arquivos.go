package formulario

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Perguntas Arquivo e Assinatura (spec 055-F2): o envio vem em multipart (respostas em JSON e os arquivos[]); cada
// resposta vira um anexo da tarefa criada, na mesma transação, e entra no campo tipo arquivos do destino, se houver.

// Limites do envio com arquivo (x-limites do contrato): 10 MB o corpo inteiro e até 5 arquivos.
const (
	corpoMaxEnvio    = 10 << 20
	maxArquivosEnvio = 5
)

// Títulos do 422 do arquivo.
const (
	tituloAssinaturaPNG    = "A assinatura tem que ser uma imagem PNG"
	tituloArquivoNaoAceito = "Tipo de arquivo não aceito"
)

// ArquivoEnviado é um arquivo do multipart, com o tipo detectado pelos bytes.
type ArquivoEnviado struct {
	nome, mime string
	dados      []byte
}

func deArquivo(tipo string) bool { return tipo == perguntaArquivo || tipo == perguntaAssinatura }

// contarArquivos: usado ao salvar, para não deixar nascer um formulário que o envio nunca consegue mandar
// (maxArquivosEnvio é o teto do multipart).
func contarArquivos(ps []PerguntaFormulario) int {
	n := 0
	for _, p := range ps {
		if deArquivo(p.Tipo) {
			n++
		}
	}
	return n
}

// lerArquivo: o índice aponta um arquivo enviado; a assinatura é PNG e o arquivo tem tipo reconhecido.
func lerArquivo(p PerguntaFormulario, i int, arqs []ArquivoEnviado) (resposta, string) {
	if i < 0 || i >= len(arqs) {
		return resposta{}, tituloRespostaInvalida
	}
	a := &arqs[i]
	switch {
	case p.Tipo == perguntaAssinatura && a.mime != "image/png":
		return resposta{}, tituloAssinaturaPNG
	case a.mime == "application/octet-stream":
		return resposta{}, tituloArquivoNaoAceito
	}
	return resposta{arquivo: a}, ""
}

// lerEnvioMultipart lê o campo respostas (o JSON do EnvioFormulario) e os arquivos, na ordem do arquivoIndice.
func lerEnvioMultipart(r *http.Request) (EnvioFormulario, []ArquivoEnviado, error) {
	var e EnvioFormulario
	err := r.ParseMultipartForm(corpoMaxEnvio)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		return e, nil, tarefa.ErrCorpoGrande
	}
	if err != nil {
		return e, nil, fmt.Errorf("ler multipart do envio: %w", err)
	}
	defer r.MultipartForm.RemoveAll() //nolint:errcheck // temporários do multipart
	dec := json.NewDecoder(strings.NewReader(r.FormValue("respostas")))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil || e.Respostas == nil {
		return e, nil, errors.New("respostas inválidas no multipart")
	}
	if e.TurnstileToken == "" {
		e.TurnstileToken = r.FormValue("turnstileToken")
	}
	arqs, err := lerArquivosEnviados(r.MultipartForm.File["arquivos"])
	return e, arqs, err
}

func lerArquivosEnviados(cabs []*multipart.FileHeader) ([]ArquivoEnviado, error) {
	if len(cabs) > maxArquivosEnvio {
		return nil, errors.New("arquivos demais no envio")
	}
	arqs := make([]ArquivoEnviado, 0, len(cabs))
	for _, c := range cabs {
		f, err := c.Open()
		if err != nil {
			return nil, fmt.Errorf("abrir arquivo do envio: %w", err)
		}
		dados, err := io.ReadAll(f)
		_ = f.Close() // só leitura
		if err != nil {
			return nil, fmt.Errorf("ler arquivo do envio: %w", err)
		}
		if len(dados) == 0 {
			return nil, errors.New("arquivo vazio no envio")
		}
		nome := tarefa.NomeDoAnexo(c.Filename)
		arqs = append(arqs, ArquivoEnviado{nome: nome, mime: midia.MimeDe(dados, nome), dados: dados})
	}
	return arqs, nil
}

// anexarDoEnvio guarda cada arquivo respondido (um por um: cada um já é a própria escrita em disco) e grava os
// anexos da tarefa numa consulta só; depois põe os ids no campo tipo arquivos do destino. As mídias guardadas
// voltam mesmo no erro, para quem chama tirar do disco se a transação desfizer.
func anexarDoEnvio(ctx context.Context, tx pgx.Tx, arq tarefa.Arquivos, f formularioPublicado, tarefaID pgtype.UUID, rs map[string]resposta) ([]pgtype.UUID, error) {
	var midias []pgtype.UUID
	var nomes, destinos []string
	for _, p := range f.perguntas {
		r, ok := rs[p.ID]
		if !ok || r.arquivo == nil {
			continue
		}
		m, err := arq.GuardarAvulsa(ctx, tx, f.tenant, r.arquivo.dados, r.arquivo.mime, r.arquivo.nome)
		if err != nil {
			return midias, fmt.Errorf("guardar arquivo do envio: %w", err)
		}
		midias, nomes, destinos = append(midias, m), append(nomes, r.arquivo.nome), append(destinos, p.Destino)
	}
	if len(midias) == 0 {
		return nil, nil
	}
	q := db.New(tx)
	linhas, err := q.CriarAnexosEmLote(ctx, db.CriarAnexosEmLoteParams{TenantID: f.tenant, TarefaID: tarefaID, MidiaIds: midias, Nomes: nomes})
	if err != nil {
		return midias, fmt.Errorf("criar anexos do envio: %w", err)
	}
	anexoPorMidia := make(map[pgtype.UUID]pgtype.UUID, len(linhas))
	for _, l := range linhas {
		anexoPorMidia[l.MidiaID] = l.ID
	}
	porCampo := map[string][]pgtype.UUID{}
	for i, m := range midias {
		if id, ehCampo := strings.CutPrefix(destinos[i], tarefa.PrefixoCampo); ehCampo {
			porCampo[id] = append(porCampo[id], anexoPorMidia[m])
		}
	}
	return midias, gravarCamposDeArquivos(ctx, q, f, tarefaID, porCampo)
}

// gravarCamposDeArquivos: só o campo que ainda é tipo arquivos da lista recebe; o que mudou desde salvo fica de fora
// (o anexo continua na tarefa). Numa consulta só, mesmo com mais de um campo.
func gravarCamposDeArquivos(ctx context.Context, q *db.Queries, f formularioPublicado, tarefaID pgtype.UUID, porCampo map[string][]pgtype.UUID) error {
	if len(porCampo) == 0 {
		return nil
	}
	campos, err := camposDaListaPorID(ctx, q, tarefa.IdentidadeDoAgente(f.tenant), f.lista)
	if err != nil {
		return err
	}
	var campoIDs []pgtype.UUID
	var valores [][]byte
	for id, anexos := range porCampo {
		c, ok := campos[id]
		if !ok || c.Tipo != tarefa.TipoCampoArquivos {
			continue
		}
		var campoID pgtype.UUID
		_ = campoID.Scan(id)             // o id veio do mapa de campos lido do banco
		valor, _ := json.Marshal(anexos) // lista de uuid: não falha
		campoIDs, valores = append(campoIDs, campoID), append(valores, valor)
	}
	if len(campoIDs) == 0 {
		return nil
	}
	if err := q.GravarValoresCamposEmLote(ctx, db.GravarValoresCamposEmLoteParams{TenantID: f.tenant, TarefaID: tarefaID,
		CampoIds: campoIDs, Valores: valores}); err != nil {
		return fmt.Errorf("gravar campos de arquivos do envio: %w", err)
	}
	return nil
}
