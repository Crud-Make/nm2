package drive

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	gdrive "github.com/Crud-Make/nm2/api/internal/plataforma/drive"
)

// O arquivo que o Google recusa é pulado com o motivo, uma vez só, e o que vem depois dele entra.
func TestArquivoRecusadoNaoTravaOsSeguintes(t *testing.T) {
	i := novaImportacao(t)
	for _, id := range []string{"a", "b", "c"} {
		i.por(id, id+".pdf", id, 1)
	}
	i.recusa["b"] = "403 cannotDownloadFile"
	r, err := i.rodar(t)
	b, _ := i.fonte(t, "b")
	c, _ := i.fonte(t, "c")
	if err != nil || r.Importados != 2 || r.Pulados != 1 || c.estado != "indexando" || b.motivo != "o dono do arquivo não deixa baixar" {
		t.Fatalf("r=%+v err=%v b=%+v c=%+v", r, err, b, c)
	}
	if r, err := i.rodar(t); err != nil || r.JaTinha != 3 || len(i.pedidos) != 0 {
		t.Fatalf("segunda rodada: r=%+v err=%v pedidos=%v", r, err, i.pedidos)
	}
}

// A falha do Google num arquivo só não é gravada: os seguintes entram e ele volta na rodada seguinte.
func TestArquivoQueNaoVeioNaoTravaOsSeguintes(t *testing.T) {
	i := novaImportacao(t)
	for _, id := range []string{"a", "b", "c"} {
		i.por(id, id+".pdf", id, 1)
	}
	i.recusa["b"] = "500 backendError"
	r, err := i.rodar(t)
	if _, achou := i.fonte(t, "b"); err != nil || achou || r.Importados != 2 || r.NaoVieram != 1 {
		t.Fatalf("r=%+v err=%v gravou=%v", r, err, achou)
	}
	delete(i.recusa, "b")
	if r, err := i.rodar(t); err != nil || r.JaTinha != 2 || r.Importados != 1 {
		t.Fatalf("segunda rodada: r=%+v err=%v", r, err)
	}
}

// Google fora do ar para a rodada na quinta falha seguida; limite de uso e credencial revogada, na primeira. Nada é gravado.
func TestRodadaParaQuandoOGoogleTodoFalha(t *testing.T) {
	casos := []struct {
		recusa  string
		pedidos int
		quer    error
	}{
		{"500 backendError", falhasSeguidas, nil},
		{"403 userRateLimitExceeded", 1, gdrive.ErrLimite},
		{"401 authError", 1, gdrive.ErrRevogado},
	}
	for _, c := range casos {
		i := novaImportacao(t)
		for n := range falhasSeguidas + 3 {
			id := fmt.Sprintf("arq%d", n)
			i.por(id, id+".pdf", id, 1)
			i.recusa[id] = c.recusa
		}
		_, err := i.rodar(t)
		if err == nil || (c.quer != nil && !errors.Is(err, c.quer)) || len(i.pedidos) != c.pedidos {
			t.Errorf("%s: err=%v pedidos=%v", c.recusa, err, i.pedidos)
		}
		if _, achou := i.fonte(t, "arq0"); achou {
			t.Errorf("%s: gravou como tratado", c.recusa)
		}
	}
}

// Arquivos que sempre falham, espalhados entre os já importados, não somam até parar: o novo no fim da pasta entra.
func TestFalhasEspalhadasNaoBarramOArquivoNovo(t *testing.T) {
	i := novaImportacao(t)
	for n := range falhasSeguidas + 1 {
		ruim, bom := fmt.Sprintf("ruim%d", n), fmt.Sprintf("bom%d", n)
		i.por(ruim, ruim+".pdf", ruim, 1)
		i.por(bom, bom+".pdf", bom, 1)
		i.recusa[ruim] = "500 backendError"
	}
	if _, err := i.rodar(t); err != nil {
		t.Fatal(err)
	}
	i.por("novo", "novo.pdf", "novo", 1)
	if _, err := i.rodar(t); err != nil || !slices.Contains(i.pedidos, "novo") {
		t.Fatalf("err=%v pedidos=%v", err, i.pedidos)
	}
}

// Pasta com mais arquivos que o limite entra em rodadas: os já tratados não contam de novo.
func TestPastaGrandeEntraEmRodadas(t *testing.T) {
	i := novaImportacao(t)
	for n := range pastaMaximo + 1 { // formulário é pulado sem download
		i.por(fmt.Sprintf("form%d", n), fmt.Sprintf("form%d", n), "", 1)
		i.arquivos[n].Mime = "application/vnd.google-apps.form"
	}
	i.por("ultimo", "ultimo.pdf", "ultimo", 1)
	if r, err := i.rodar(t); err != nil || r.Pulados != pastaMaximo || !r.Resta {
		t.Fatalf("primeira rodada: %+v %v", r, err)
	}
	if r, err := i.rodar(t); err != nil || r.JaTinha != pastaMaximo || r.Pulados != 1 || r.Importados != 1 || r.Resta {
		t.Fatalf("segunda rodada: %+v %v", r, err)
	}
}
