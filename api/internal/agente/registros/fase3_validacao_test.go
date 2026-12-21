package registros

import (
	"os"
	"slices"
	"strconv"
	"testing"
)

// Valores de referência da conferência do Thiago (ponto de controle da spec 094, seção 2).
const (
	f3RefSHA256    = "024fa73496ff946a8e969bb19605cc2aec3e67f39c385b24bb3a079fddd5d425"
	f3RefMD5       = "fab299ff885076cb2d3b852a6bedc4a2"
	f3RefBytes     = 293849
	f3RefRegistros = 573
)

// TestFase3Validacao valida localmente a base histórica (spec 094, Fase 3): integridade, carga, permissões,
// contagens, rastreabilidade e listagem, pelo caminho da produção e sem modelo de IA. Só roda com NM_FASE3_ARQUIVO.
func TestFase3Validacao(t *testing.T) {
	caminho := os.Getenv("NM_FASE3_ARQUIVO")
	if caminho == "" {
		t.Skip("sem NM_FASE3_ARQUIVO: a validação da Fase 3 só roda localmente, com o arquivo")
	}
	esp, err := f3LerEsperado()
	if err != nil {
		t.Fatal(err)
	}
	dados, err := os.ReadFile(caminho) //nolint:gosec // só leitura do arquivo que quem roda indicou (NM_FASE3_ARQUIVO); nunca copiado nem alterado
	if err != nil {
		t.Fatal("não li o arquivo indicado em NM_FASE3_ARQUIVO")
	}
	br := f3LerBruto(dados)
	blocos := []*f3Bloco{f3Integridade(br, esp)}
	a := f3NovoAmbiente(t)
	carga := a.f3Carregar(t, dados, esp, br)
	blocos = append(blocos, carga)
	if a.foto.Valid {
		blocos = append(blocos, a.f3Permissoes(t, br), a.f3Contagens(t, br), a.f3Rastreio(t, br), a.f3Listagem(t, br))
	} else {
		for n, nome := range map[int]string{3: "Permissões", 4: "Contagens, filtros e agrupamentos", 5: "Rastreabilidade", 6: "Listagem"} {
			b := &f3Bloco{n: n, nome: nome}
			b.falha("não roda: a carga não gravou a fotografia")
			blocos = append(blocos, b)
		}
		f3Ordenar(blocos)
	}
	for _, b := range blocos {
		f3Logar(t, b)
		if !b.aprovado() {
			t.Fail()
		}
	}
	if err := f3Relatorio(os.Getenv("NM_FASE3_RELATORIO"), blocos); err != nil {
		t.Errorf("relatório: %v", err)
	}
}

func f3Ordenar(bs []*f3Bloco) { slices.SortFunc(bs, func(x, y *f3Bloco) int { return x.n - y.n }) }

func f3LerEsperado() (f3Esperado, error) {
	e := f3Esperado{sha256: f3RefSHA256, md5: f3RefMD5, bytes: f3RefBytes, registros: f3RefRegistros}
	if v := os.Getenv("NM_FASE3_SHA256"); v != "" {
		e.sha256 = v
	}
	if v := os.Getenv("NM_FASE3_MD5"); v != "" {
		e.md5 = v
	}
	for nome, dst := range map[string]*int{"NM_FASE3_BYTES": &e.bytes, "NM_FASE3_REGISTROS": &e.registros} {
		if v := os.Getenv(nome); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				return e, err
			}
			*dst = n
		}
	}
	return e, nil
}

// f3Integridade é o bloco 1, só sobre os bytes, pelo leitor independente.
func f3Integridade(br f3Bruto, esp f3Esperado) *f3Bloco {
	b := &f3Bloco{n: 1, nome: "Integridade do arquivo bruto"}
	b.conta("bytes", br.bytes)
	b.conta("linhas", br.linhas)
	b.conta("ids", len(br.ids))
	b.conta("duplicados", br.duplicados())
	b.conta("ilegiveis", br.ilegiveis)
	b.conta("fora_de_15_campos", br.foraDe15)
	b.igual("bytes", br.bytes, esp.bytes)
	b.igual("linhas", br.linhas, esp.registros)
	b.igual("IDs únicos", len(br.ids), esp.registros)
	b.igual("IDs duplicados", br.duplicados(), 0)
	b.igual("linhas ilegíveis", br.ilegiveis, 0)
	b.igual("linhas sem 15 campos", br.foraDe15, 0)
	if br.md5 != esp.md5 {
		b.falha("MD5 diferente da referência")
	}
	if br.sha256 != esp.sha256 {
		b.falha("SHA256 diferente da referência")
	}
	b.detalhe("SHA256 do arquivo: %s", br.sha256)
	b.detalhe("MD5 do arquivo: %s", br.md5)
	return b
}
