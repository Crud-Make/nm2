package minutas

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// envioArquivo é o que cada rota de upload aceita (x-limites do contrato); aceitos nil = quem lê decide (a planilha).
type envioArquivo struct {
	maximo  int64
	aceitos []string
	rotulo  string // como o 422 descreve os tipos aceitos
}

// recebido é o arquivo já no disco temporário, com o mime provado pelos bytes e os campos de texto do form.
type recebido struct {
	temp   temporario
	mime   string
	nome   string // nome do arquivo enviado, só para mostrar
	campos map[string]string
}

var errSemArquivo = errors.New("campo arquivo ausente")

// receberArquivo lê o multipart em fluxo (100 MB não passam pela memória) e confere o tipo pelo conteúdo.
func (a *Arquivos) receberArquivo(w http.ResponseWriter, r *http.Request, tenant string, e envioArquivo) (recebido, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, e.maximo)
	rec, err := a.lerPartes(r, tenant)
	if _, grande := errors.AsType[*http.MaxBytesError](err); grande {
		a.disco.descartar(rec.temp)
		sessao.Problema(w, http.StatusRequestEntityTooLarge, "arquivo grande demais")
		return recebido{}, false
	}
	if err != nil {
		a.disco.descartar(rec.temp)
		sessao.Problema(w, http.StatusBadRequest, "envie o campo arquivo em multipart/form-data")
		return recebido{}, false
	}
	if rec.mime, err = a.mimeDoTemporario(rec.temp); err != nil {
		a.disco.descartar(rec.temp)
		erroInternoArquivo(w, r, "ler arquivo recebido", err)
		return recebido{}, false
	}
	if e.aceitos != nil && !slices.Contains(e.aceitos, rec.mime) {
		a.disco.descartar(rec.temp)
		recusarArquivo(w, "Tipo de arquivo não aceito", "envie "+e.rotulo)
		return recebido{}, false
	}
	return rec, true
}

// lerPartes grava a parte arquivo no disco e guarda as outras (curtas) como texto.
func (a *Arquivos) lerPartes(r *http.Request, tenant string) (recebido, error) {
	partes, err := r.MultipartReader()
	if err != nil {
		return recebido{}, fmt.Errorf("multipart: %w", err)
	}
	rec := recebido{campos: map[string]string{}}
	for {
		p, err := partes.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return rec, fmt.Errorf("parte do multipart: %w", err)
		}
		if err := a.lerParte(p, tenant, &rec); err != nil {
			return rec, err
		}
	}
	if rec.temp.nome == "" {
		return rec, errSemArquivo
	}
	return rec, nil
}

// lerParte trata uma parte; arquivo repetido no form é recusado para não sobrar temporário.
func (a *Arquivos) lerParte(p *multipart.Part, tenant string, rec *recebido) error {
	defer p.Close() //nolint:errcheck // só leitura
	if p.FormName() != "arquivo" {
		v, err := io.ReadAll(io.LimitReader(p, 1024))
		rec.campos[p.FormName()] = strings.TrimSpace(string(v))
		return err
	}
	if rec.temp.nome != "" {
		return errors.New("mais de um arquivo")
	}
	t, err := a.disco.gravar(tenant, p)
	if err != nil {
		return err
	}
	rec.temp, rec.nome = t, nomeArquivoSeguro(p.FileName())
	return nil
}

// mimeDoTemporario abre o temporário só para olhar os bytes.
func (a *Arquivos) mimeDoTemporario(t temporario) (string, error) {
	f, err := a.disco.raiz.Open(path.Join(t.pasta, t.nome))
	if err != nil {
		return "", fmt.Errorf("abrir temporário: %w", err)
	}
	defer f.Close() //nolint:errcheck // só leitura
	return mimeDoArquivo(f, t.tamanho), nil
}

// nomeArquivoSeguro tira caminho e limita o tamanho; o nome só aparece na tela, o disco usa o id.
func nomeArquivoSeguro(nome string) string {
	nome = path.Base(strings.ReplaceAll(nome, "\\", "/"))
	if nome == "." || nome == "/" || nome == "" {
		return "arquivo"
	}
	r := []rune(nome)
	return string(r[:min(len(r), 200)])
}
