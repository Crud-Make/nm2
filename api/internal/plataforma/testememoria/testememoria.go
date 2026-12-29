// Package testememoria gera arquivo grande na hora e mede o pico de memória do envio, para os testes.
package testememoria

import (
	"bytes"
	"io"
	"mime/multipart"
	"runtime"
	"strings"
	"testing"
	"time"
)

// Grande é o arquivo dos testes; Teto é o pico aceito, com folga para o coletor: quem carrega o arquivo passa de Grande.
const (
	Grande = 120 << 20
	Teto   = 40 << 20
)

type letras struct{}

func (letras) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'A'
	}
	return len(p), nil
}

// Arquivo devolve um conteúdo de tamanho bytes que começa por inicio e não existe inteiro em lugar nenhum.
func Arquivo(inicio string, tamanho int64) io.Reader {
	return io.LimitReader(io.MultiReader(strings.NewReader(inicio), letras{}), tamanho)
}

// Formulario monta o multipart com os campos e, por último, o arquivo no campo "arquivo"; devolve o corpo e o Content-Type.
func Formulario(t *testing.T, campos map[string]string, nome string, conteudo io.Reader) (io.Reader, string) {
	t.Helper()
	var cabeca bytes.Buffer
	mw := multipart.NewWriter(&cabeca)
	for k, v := range campos {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := mw.CreateFormFile("arquivo", nome); err != nil {
		t.Fatal(err)
	}
	return io.MultiReader(&cabeca, conteudo, strings.NewReader("\r\n--"+mw.Boundary()+"--\r\n")), mw.FormDataContentType()
}

// Pico devolve quanto o heap cresceu, no máximo, enquanto f rodava.
func Pico(t *testing.T, f func()) uint64 {
	t.Helper()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	inicio, pico := m.HeapAlloc, m.HeapAlloc
	fim, parou := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(parou)
		for {
			runtime.ReadMemStats(&m)
			pico = max(pico, m.HeapAlloc)
			select {
			case <-fim:
				return
			case <-time.After(2 * time.Millisecond):
			}
		}
	}()
	f()
	close(fim)
	<-parou
	t.Logf("pico de memória: %d MB", (pico-inicio)>>20)
	return pico - inicio
}
