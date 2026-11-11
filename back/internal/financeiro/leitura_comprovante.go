package financeiro

import (
	"encoding/json"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/financeiro/internal/db"
)

const (
	formatoData          = "2006-01-02"
	maxTokensComprovante = 300
	maximoTexto          = 200 // CHECK de banco e pagador (migration 0118)
	motivoSemValor       = "A IA não conseguiu ler o valor na imagem."
)

// instrucaoComprovante segue a regra do NM ONE (item 23: supabase/functions/ia-ler-comprovantes/index.ts:29-47).
const instrucaoComprovante = `Você olha imagens recebidas no WhatsApp de um escritório de advocacia e diz se aquilo é um
comprovante de pagamento (PIX, TED, DOC, boleto pago, transferência).

Responda só com este JSON:
{"eh_comprovante":true,"valor":null,"pago_em":null,"banco":null,"pagador":null,"confianca":"alta | media | baixa"}

Regras:
1. Se não for comprovante de pagamento, devolva {"eh_comprovante":false} e mais nada. Foto de documento, selfie,
print de conversa ou foto de processo não é comprovante.
2. Só preencha um campo se estiver legível na imagem; o que não der para ler fica null. Nunca chute valor nem data.
3. "valor" é o valor da transferência em reais, número com ponto decimal (1200.50): não é saldo, limite nem taxa.
4. "confianca": alta = imagem nítida e campos claros; media = legível, mas algum campo duvidoso; baixa = você está
adivinhando, e então devolva os campos como null.
5. "pago_em" no formato AAAA-MM-DD. Se a imagem mostrar só dia e mês, use o ano da data em que a mensagem foi
recebida, informada junto.`

// respostaComprovante é o JSON que o modelo devolve.
type respostaComprovante struct {
	EhComprovante bool     `json:"eh_comprovante"`
	Valor         *float64 `json:"valor"`
	PagoEm        *string  `json:"pago_em"`
	Banco         *string  `json:"banco"`
	Pagador       *string  `json:"pagador"`
	Confianca     string   `json:"confianca"`
}

// leitura é o que se grava de uma imagem.
type leitura struct {
	resultado string
	valor     pgtype.Int8
	pagoEm    pgtype.Date
	banco     pgtype.Text
	pagador   pgtype.Text
	confianca string
}

// lerResposta tira o JSON da resposta; o que não é legível vira nulo, nunca um chute.
func lerResposta(texto string) (leitura, bool) {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return leitura{}, false
	}
	var r respostaComprovante
	if err := json.Unmarshal([]byte(texto[ini:fim+1]), &r); err != nil {
		return leitura{}, false
	}
	if !r.EhComprovante {
		return leitura{resultado: lidaNaoComprovante}, true
	}
	l := leitura{resultado: lidaComprovante, banco: textoCurto(r.Banco), pagador: textoCurto(r.Pagador), confianca: r.Confianca}
	if l.confianca != "alta" && l.confianca != "media" && l.confianca != "baixa" {
		l.confianca = "media" // o padrão do NM ONE
	}
	if r.Valor != nil && *r.Valor > 0 && *r.Valor < 1e12 {
		l.valor = pgtype.Int8{Int64: int64(math.Round(*r.Valor * 100)), Valid: true}
	}
	if r.PagoEm != nil {
		if d, err := time.Parse(formatoData, strings.TrimSpace(*r.PagoEm)); err == nil {
			l.pagoEm = pgtype.Date{Time: d, Valid: true}
		}
	}
	return l, true
}

// textoCurto apara e corta no limite da coluna; vazio vira nulo.
func textoCurto(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	r := []rune(strings.TrimSpace(*s))
	if len(r) == 0 {
		return pgtype.Text{}
	}
	return pgtype.Text{String: string(r[:min(len(r), maximoTexto)]), Valid: true}
}

// paraGravar monta o comprovante 'novo' (a IA nunca dá baixa); a parcela é sugerida na leitura da lista (item 25).
func (l leitura) paraGravar(img db.ImagensParaLerRow) db.RegistrarComprovanteParams {
	p := db.RegistrarComprovanteParams{
		TenantID: img.TenantID, ContatoID: img.ContatoID, MensagemID: img.MensagemID, ValorCentavos: l.valor,
		PagoEm: l.pagoEm, Banco: l.banco, Pagador: l.pagador, MidiaID: img.MidiaID, Confianca: l.confianca,
		RecebidoEm: img.EnviadaEm,
	}
	if !l.valor.Valid {
		p.Motivo = pgtype.Text{String: motivoSemValor, Valid: true}
	}
	return p
}
