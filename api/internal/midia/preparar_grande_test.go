package midia

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"testing/iotest"

	"github.com/Crud-Make/nm2/api/internal/plataforma/testememoria"
)

// sobras lista os arquivos na pasta do escritório de teste.
func sobras(t *testing.T, m *Modulo) []string {
	t.Helper()
	itens, err := os.ReadDir(filepath.Join(m.arquivos.(*disco).raiz.Name(), tenantDeTeste.String()))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	var nomes []string
	for _, i := range itens {
		nomes = append(nomes, i.Name())
	}
	return nomes
}

// Spec 005, cenário 5: o documento grande da caixa vai aos pedaços para o disco; fechado sem virar mídia, some.
func TestPreparar_ArquivoGrandeNaoEncheAMemoria(t *testing.T) {
	m := novoModulo(t, nil)
	const tamanho = 90 << 20 // o documento do WhatsApp vai até 100 MB
	pico := testememoria.Pico(t, func() {
		p, err := m.Preparar(t.Context(), tenantDeTeste, CanalWhatsApp, testememoria.Arquivo("%PDF-1.4\n", tamanho), "g.pdf", false)
		if err != nil {
			t.Error(err)
			return
		}
		if p.Arquivo.Tamanho != tamanho || len(sobras(t, m)) != 1 {
			t.Errorf("tamanho %d, no disco %v", p.Arquivo.Tamanho, sobras(t, m))
		}
		p.Arquivo.Fechar()
	})
	if pico > testememoria.Teto {
		t.Errorf("pico = %d MB, quero até %d MB", pico>>20, testememoria.Teto>>20)
	}
	if s := sobras(t, m); len(s) != 0 {
		t.Errorf("sobrou %v", s)
	}
}

// Recusado pelo canal, acima do limite, cancelado no meio ou voz que não converte: nada fica no disco.
func TestPreparar_RecusaNaoDeixaArquivo(t *testing.T) {
	m := novoModulo(t, nil)
	casos := []struct {
		nome     string
		conteudo io.Reader
		voz      bool
	}{
		{"imagem acima de 5 MB", testememoria.Arquivo("\x89PNG\r\n\x1a\n", 6<<20), false},
		{"acima de 100 MB", testememoria.Arquivo("%PDF-1.4\n", MaximoUpload+1), false},
		{"cancelado", io.MultiReader(testememoria.Arquivo("%PDF-1.4\n", 1<<20), iotest.ErrReader(errors.New("a pessoa cancelou"))), false},
		{"voz corrompida", testememoria.Arquivo("\x1a\x45\xdf\xa3", 1<<20), true},
		{"imagem como voz", testememoria.Arquivo("\x89PNG\r\n\x1a\n", 1<<10), true},
	}
	for _, c := range casos {
		if _, err := m.Preparar(t.Context(), tenantDeTeste, CanalWhatsApp, c.conteudo, "a", c.voz); err == nil {
			t.Errorf("%s: aceito, quero recusa", c.nome)
		}
		if s := sobras(t, m); len(s) != 0 {
			t.Errorf("%s deixou %v", c.nome, s)
		}
	}
}

// A transação voltou depois de guardar: Desfazer tira o arquivo que já tinha nome definitivo.
func TestParcial_DesfazerTiraOFixado(t *testing.T) {
	m := novoModulo(t, nil)
	p, err := m.GravarParcial(tenantDeTeste, testememoria.Arquivo("a", 10), 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Fixar(tenantDeTeste.String() + "/final"); err != nil {
		t.Fatal(err)
	}
	p.Fechar()
	if s := sobras(t, m); len(s) != 1 || s[0] != "final" {
		t.Fatalf("depois de fixar e fechar = %v", s)
	}
	p.Desfazer()
	if s := sobras(t, m); len(s) != 0 {
		t.Errorf("depois de desfazer = %v", s)
	}
}
