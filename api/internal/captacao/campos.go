package captacao

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

// maxCamposExtras é o teto da spec 011 (item 9) para campos desconhecidos guardados.
const maxCamposExtras = 50

// Lead é o que o formulário ou o outro sistema mandou, já separado nos campos que o NM entende.
type Lead struct {
	Nome, Telefone, Email, Mensagem, IDExterno string
	Consentimento                              bool
	Extras                                     map[string]string
}

// chavesDePlataforma são as que o construtor de formulário acrescenta e que ninguém preencheu (lista do nm-connect).
var chavesDePlataforma = map[string]bool{
	"__refer": true, "__form_id": true, "__is_ajax": true, "__queried_post_id": true, "_wpnonce": true,
	"_wp_http_referer": true, "_jet_engine_refer": true, "_jet_engine_booking_form_id": true, "jfb_preview_nonce": true,
}

var apelidos = map[string]string{
	"nome": "nome", "name": "nome", "full_name": "nome", "fullname": "nome",
	"telefone": "telefone", "phone": "telefone", "whatsapp": "telefone", "celular": "telefone", "phone_number": "telefone", "tel": "telefone",
	"email": "email", "e-mail": "email", "mail": "email",
	"mensagem": "mensagem", "message": "mensagem",
	"consentimento": "consentimento", "consent": "consentimento",
	"idexterno": "idExterno", "id_externo": "idExterno", "external_id": "idExterno",
}

// lerLead lê JSON (objeto) ou form-urlencoded; erro quando o corpo não é nenhum dos dois.
func lerLead(tipo string, corpo []byte) (Lead, error) {
	campos, err := camposDo(tipo, corpo)
	if err != nil {
		return Lead{}, err
	}
	l := Lead{Extras: map[string]string{}}
	for chave, valor := range campos {
		valor = strings.TrimSpace(valor)
		switch apelidos[strings.ToLower(chave)] {
		case "nome":
			l.Nome = valor
		case "telefone":
			l.Telefone = valor
		case "email":
			l.Email = valor
		case "mensagem":
			l.Mensagem = valor
		case "idExterno":
			l.IDExterno = valor
		case "consentimento":
			l.Consentimento = aceitou(valor)
		default:
			if !chavesDePlataforma[chave] && valor != "" && len(l.Extras) < maxCamposExtras {
				l.Extras[chave] = valor
			}
		}
	}
	return l, nil
}

func aceitou(v string) bool {
	switch strings.ToLower(v) {
	case "true", "1", "on", "sim", "yes", "s":
		return true
	}
	return false
}

func camposDo(tipo string, corpo []byte) (map[string]string, error) {
	if strings.HasPrefix(tipo, "application/x-www-form-urlencoded") {
		v, err := url.ParseQuery(string(corpo))
		if err != nil {
			return nil, fmt.Errorf("ler formulário: %w", err)
		}
		saida := make(map[string]string, len(v))
		for k := range v {
			saida[k] = v.Get(k)
		}
		return saida, nil
	}
	var bruto map[string]any
	if err := json.Unmarshal(corpo, &bruto); err != nil {
		return nil, fmt.Errorf("ler json: %w", err)
	}
	saida := make(map[string]string, len(bruto))
	for k, v := range bruto {
		switch x := v.(type) {
		case string:
			saida[k] = x
		case bool:
			saida[k] = strconv.FormatBool(x)
		case float64:
			saida[k] = strconv.FormatFloat(x, 'f', -1, 64)
		}
	}
	return saida, nil
}
