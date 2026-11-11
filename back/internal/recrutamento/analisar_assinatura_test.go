package recrutamento

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
)

var heic = append([]byte{0, 0, 0, 24}, []byte("ftypheic0000mif1heic")...)

const respostaIA = "```json\n" + `{"nome_legivel":true,"nome_extraido":"Ana","assinatura_presente":true,
"assinatura_autentica":true,"qualidade_imagem":"boa","confianca":99,"observacoes":"ok"}` + "\n```"

// enviarEAnalisar sobe a foto, confere o job na mesma transação e roda a análise com o falso.
func (c cenario) enviarEAnalisar(t *testing.T, foto []byte, estourado bool, roteiro ...iateste.Passo) (Detalhe, *iateste.Falso) {
	t.Helper()
	criado := c.cadastrar(t)
	if code := c.foto(t, criado.Link, foto); code != http.StatusAccepted {
		t.Fatalf("foto: %d", code)
	}
	var args AnalisarArgs
	if err := c.pool.QueryRow(t.Context(), `SELECT args FROM river_job WHERE kind = $1 AND args->>'candidato_id' = $2`,
		AnalisarArgs{}.Kind(), criado.ID).Scan(&args); err != nil {
		t.Fatalf("job na mesma transação: %v", err)
	}
	falso := iateste.Novo(roteiro...)
	somado := 0.0
	c.s.LigarIA(falso, Teto{
		Estourado: func(context.Context, pgtype.UUID) bool { return estourado },
		Somar:     func(_ context.Context, _ pgtype.UUID, centavos float64) { somado += centavos },
	})
	var tenant, cand, midia pgtype.UUID
	_ = tenant.Scan(args.TenantID)
	_ = cand.Scan(args.CandidatoID)
	_ = midia.Scan(args.MidiaID)
	for range 2 { // repetir o job não muda o resultado nem chama a IA de novo
		if err := c.s.Analisar(t.Context(), tenant, cand, midia); err != nil {
			t.Fatal(err)
		}
	}
	var d Detalhe
	_ = json.Unmarshal(c.chamar(t, "a-atendente", http.MethodGet, "/v1/candidatos/"+criado.ID, nil).Body.Bytes(), &d)
	if d.Assinatura != "pendente" {
		t.Fatalf("a IA decidiu sozinha: %+v", d)
	}
	return d, falso
}

func TestAnalise_ProntaSemDecidir(t *testing.T) {
	c := montar(t)
	passo := iateste.Texto(respostaIA)
	passo.Resposta.Uso.CustoCentavos = 1.5
	d, falso := c.enviarEAnalisar(t, png, false, passo)
	a := d.Analise
	if a.Situacao != analisePronta || a.NomeExtraido != "Ana" || a.Confianca == nil || *a.Confianca != 99 {
		t.Fatalf("análise: %+v", a)
	}
	p := falso.Pedidos()
	if len(p) != 1 || len(p[0].Mensagens[0].Imagens) != 1 || p[0].Mensagens[0].Imagens[0].Tipo != "image/png" {
		t.Fatalf("pedido: %+v", p)
	}
}

func TestAnalise_NaoAnalisada(t *testing.T) {
	c := montar(t)
	for nome, f := range map[string]struct {
		foto      []byte
		estourado bool
		obs       string
	}{"heic": {heic, false, obsFormato}, "teto": {png, true, obsTeto}} {
		d, falso := c.enviarEAnalisar(t, f.foto, f.estourado)
		if d.Analise.Situacao != analiseNaoAnalisada || d.Analise.Observacoes != f.obs || len(falso.Pedidos()) != 0 {
			t.Fatalf("%s: %+v", nome, d.Analise)
		}
	}
}

func TestAnalise_Falhou(t *testing.T) {
	c := montar(t)
	for nome, passo := range map[string]iateste.Passo{
		"chave recusada":  iateste.Falha(ia.ErrChaveRecusada),
		"fora do formato": iateste.Texto(`{"confianca": 150}`),
	} {
		d, _ := c.enviarEAnalisar(t, png, false, passo)
		if d.Analise.Situacao != analiseFalhou {
			t.Fatalf("%s: %+v", nome, d.Analise)
		}
	}
}
