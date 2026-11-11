package calculo

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

var pdfMinimo = []byte("%PDF-1.7\n1 0 obj\n<<>>\nendobj\n")

const leituraDoModelo = "Segue:\n```json\n" + `{"reconhecido":true,"tipo_do_documento":"carta de concessão","nome":"Maria","cpf":"123.456.789-09",` +
	`"nb":"1234567890","especie":"aposentadoria por idade","der":"2025-03-10","dib":null,"rmi":"R$ 1.320,45",` +
	`"data_da_decisao":"2025-05-02","resultado":"concedido","motivo_do_indeferimento":null,"protocolo":null,` +
	`"trechos":{"der":"DER: 10/03/2025","rmi":"RMI R$ 1.320,45","especie":null},"observacao":null}` + "\n```"

func leitorDeTeste(m ia.Modelo, estourado bool, tenants *[]pgtype.UUID) *Leitor {
	return &Leitor{Modelo: m, TemChave: func(context.Context) bool { return true }, Teto: Teto{
		Estourado: func(context.Context, pgtype.UUID) bool { return estourado },
		Somar:     func(_ context.Context, t pgtype.UUID, _ float64) { *tenants = append(*tenants, t) },
	}}
}

// Itens 14 e 16, C3-C5: a proposta volta com trechos, RMI em centavos e CPF só dígitos; o gasto vai ao tenant da sessão.
func TestLerDocumentoINSS_Proposta(t *testing.T) {
	var somados []pgtype.UUID
	tenant := pgtype.UUID{Bytes: [16]byte{7}, Valid: true}
	p, err := leitorDeTeste(iateste.Novo(iateste.Texto(leituraDoModelo)), false, &somados).
		LerDocumentoINSS(t.Context(), tenant, Documento{Tipo: ia.TipoPDF, Dados: pdfMinimo})
	if err != nil {
		t.Fatal(err)
	}
	if !p.Reconhecido || *p.Cpf != "12345678909" || *p.RmiCentavos != 132045 || *p.Der != "2025-03-10" ||
		p.Dib != nil || *p.Trechos.Der != "DER: 10/03/2025" || p.Trechos.Especie != nil {
		t.Errorf("proposta: %+v", p)
	}
	if len(somados) != 1 || somados[0] != tenant {
		t.Errorf("teto somado em %v, quer só o tenant da sessão", somados)
	}
}

// C5: RMI zero, negativa ou ilegível vira nulo; número é convertido em centavos sem perder o arredondamento.
func TestRmiEmCentavos(t *testing.T) {
	casos := map[string]int64{`1320.45`: 132045, `"R$ 1.320,45"`: 132045, `0.1`: 10, `0`: -1, `-5`: -1, `null`: -1, `"sem valor"`: -1}
	for bruto, quer := range casos {
		got := rmiEmCentavos([]byte(bruto))
		if (got == nil) != (quer == -1) || (got != nil && *got != quer) {
			t.Errorf("rmiEmCentavos(%s) = %v, quer %d", bruto, got, quer)
		}
	}
}

// C6 e item 15: sem chave, teto estourado e erro do provedor voltam com o motivo traduzido, sem chamar o modelo à toa.
func TestLerDocumentoINSS_Erros(t *testing.T) {
	doc := Documento{Tipo: ia.TipoPDF, Dados: pdfMinimo}
	var somados []pgtype.UUID
	casos := []struct {
		nome   string
		leitor *Leitor
		motivo string
	}{
		{"teto estourado", leitorDeTeste(iateste.Novo(), true, &somados), motivoSemCredito},
		{"crédito do provedor", leitorDeTeste(iateste.Novo(iateste.Falha(fmt.Errorf("%w: status 402", ia.ErrChaveRecusada))), false, &somados), motivoSemCredito},
		{"chave recusada", leitorDeTeste(iateste.Novo(iateste.Falha(fmt.Errorf("%w: status 401", ia.ErrChaveRecusada))), false, &somados), motivoChaveInvalida},
		{"limite", leitorDeTeste(iateste.Novo(iateste.Falha(ia.ErrIndisponivel)), false, &somados), motivoLimite},
		{"fora do formato", leitorDeTeste(iateste.Novo(iateste.Texto("não sei")), false, &somados), motivoFalha},
		{"sem modelo", &Leitor{}, motivoSemChave},
	}
	for _, c := range casos {
		_, err := c.leitor.LerDocumentoINSS(t.Context(), pgtype.UUID{}, doc)
		if e, ok := errors.AsType[*ErroLeitura](err); !ok || e.Motivo != c.motivo {
			t.Errorf("%s: erro %v, quer motivo %s", c.nome, err, c.motivo)
		}
	}
}

// Item 14: vazio, outro tipo e acima de 10 MB são recusados; PDF e foto passam.
func TestDocumentoAceito(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n0000")
	grande := append(append([]byte{}, pdfMinimo...), make([]byte, arquivoMaxLeitura)...)
	casos := []struct {
		nome  string
		dados []byte
		ok    bool
	}{{"pdf", pdfMinimo, true}, {"png", png, true}, {"vazio", nil, false}, {"texto", []byte("oi"), false}, {"grande", grande, false}}
	for _, c := range casos {
		if _, err := documentoAceito(c.dados); (err == nil) != c.ok {
			t.Errorf("%s: erro %v", c.nome, err)
		}
	}
}

// Item 14: o handler recusa arquivo de outro tipo com 422 antes de chamar a IA.
func TestLerHTTP_TipoErradoDa422(t *testing.T) {
	var corpo bytes.Buffer
	mw := multipart.NewWriter(&corpo)
	parte, _ := mw.CreateFormFile("arquivo", "nota.txt")
	_, _ = parte.Write([]byte("só texto"))
	_ = mw.Close()
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/calculos/documentos-inss/leitura", &corpo)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	(&Leitor{Modelo: iateste.Novo()}).lerHTTP(w, r)
	if w.Code != http.StatusUnprocessableEntity {
		t.Errorf("status %d, quer 422", w.Code)
	}
}
