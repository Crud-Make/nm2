package tarefa

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Da resposta à tarefa (spec 055-F): o nome, a descrição rica, o prazo, a prioridade e os campos personalizados.
// Tudo entra como texto puro nos blocos (nenhum HTML é montado aqui), e o JSON da resposta escapa o resto.

// formularioPublicado é o formulário achado pelo token, com perguntas e config já lidas.
type formularioPublicado struct {
	tenant, id, lista pgtype.UUID
	nome, descricao   string
	perguntas         []PerguntaFormulario
	config            ConfigFormulario
}

// paramsDoEnvio monta a linha da tarefa: origem formulario, sem quem criou, com chave e motivo (CHECK da 0075).
func paramsDoEnvio(f formularioPublicado, rs map[string]resposta) db.CriarTarefaParams {
	nome, _ := cortarRunas(f.nome+" — envio", 500)
	p := db.CriarTarefaParams{TenantID: f.tenant, Prioridade: "media", Origem: OrigemFormulario,
		ChaveOrigem: textoOuNulo(rand.Text()), PrazoComHora: pgtype.Bool{Valid: true}}
	p.Motivo = textoOuNulo(cortado("Formulário "+f.nome, 500))
	for _, pg := range f.perguntas {
		r, ok := rs[pg.ID]
		if !ok {
			continue
		}
		switch pg.Destino {
		case destinoNome:
			nome = r.texto
		case destinoPrioridade:
			p.Prioridade = rotulosPrior[r.texto]
		case destinoPrazo:
			p.Prazo = pgtype.Timestamptz{Time: r.data, Valid: true}
		}
	}
	p.Descricao = nome
	p.DescricaoRica = descricaoDoEnvio(f, rs)
	return p
}

func cortado(s string, maximo int) string {
	c, _ := cortarRunas(s, maximo)
	return c
}

// textoDaResposta é a resposta como a pessoa leria: opções separadas por vírgula, data em DD/MM/AAAA.
func textoDaResposta(p PerguntaFormulario, r resposta) string {
	switch p.Tipo {
	case perguntaVariasEscolhas:
		return strings.Join(r.opcoes, ", ")
	case perguntaData:
		return r.data.Format("02/01/2006")
	case perguntaPessoas:
		nomes := make([]string, len(r.pessoas))
		for i, p := range r.pessoas {
			nomes[i] = p.Nome
		}
		return strings.Join(nomes, ", ")
	}
	return r.texto
}

// avisoCortada fecha a descrição do envio que passaria do teto do contrato (maxTextoTotal).
const avisoCortada = "(resposta cortada)"

// descricaoDoEnvio junta as respostas de destino descricao e, com respostasNaDescricao, título e resposta de cada
// pergunta respondida; sem nada, a tarefa fica sem descrição rica.
func descricaoDoEnvio(f formularioPublicado, rs map[string]resposta) []byte {
	var blocos []BlocoDescricao
	bloco := func(tipo, texto string) {
		blocos = append(blocos, BlocoDescricao{ID: fmt.Sprintf("f%d", len(blocos)+1), Tipo: tipo, Texto: cortado(texto, maxTextoBloco)})
	}
	for _, p := range f.perguntas {
		if r, ok := rs[p.ID]; ok && p.Destino == destinoDescricao {
			bloco("paragrafo", textoDaResposta(p, r))
		}
	}
	if f.config.RespostasNaDescricao {
		for _, p := range f.perguntas {
			if r, ok := rs[p.ID]; ok && !deArquivo(p.Tipo) { // o arquivo e a assinatura ficam só no anexo
				bloco("titulo", p.Titulo)
				bloco("paragrafo", textoDaResposta(p, r))
			}
		}
	}
	if len(blocos) == 0 {
		return nil
	}
	b, _ := json.Marshal(DescricaoRica{Blocos: cortarNoTeto(blocos)}) // struct só com texto: não falha
	return b
}

// cortarNoTeto: passando do teto do total (maxTextoTotal), o bloco que estoura é cortado e fecha com o aviso, e os
// seguintes ficam de fora. Quem responde não recebe 422 por isso.
func cortarNoTeto(blocos []BlocoDescricao) []BlocoDescricao {
	total := 0
	for _, b := range blocos {
		total += utf8.RuneCountInString(b.Texto)
	}
	if total <= maxTextoTotal {
		return blocos
	}
	cabe := maxTextoTotal - utf8.RuneCountInString(avisoCortada) - 1 // o espaço antes do aviso
	for i, b := range blocos {
		n := utf8.RuneCountInString(b.Texto)
		if n <= cabe {
			cabe -= n
			continue
		}
		blocos[i].Texto = strings.TrimSpace(cortado(b.Texto, cabe) + " " + avisoCortada)
		return blocos[:i+1]
	}
	return blocos // não chega aqui: o total passou do teto
}

// valoresDoEnvio converte as respostas de destino campo:<id> no valor do campo; campo que saiu da lista ou mudou de
// tipo desde que o formulário foi salvo fica de fora (a resposta continua na descrição, se ela vai para lá). Telefone
// que não vira E.164 para o campo Telefone é 422 na pergunta.
func valoresDoEnvio(f formularioPublicado, rs map[string]resposta, campos map[string]CampoPersonalizado) ([]valorNovo, error) {
	var vs []valorNovo
	for _, p := range f.perguntas {
		id, ehCampo := strings.CutPrefix(p.Destino, prefixoCampo)
		r, respondida := rs[p.ID]
		c, existe := campos[id]
		if !ehCampo || !respondida || !existe {
			continue
		}
		if c.Tipo == tipoCampoTelefone {
			tel, ok := telefoneE164(r.texto)
			if !ok {
				return nil, recusaResposta(p.ID, tituloTelefoneInvalido)
			}
			r.texto = tel
		}
		if v := valorDoCampo(p, r, c); v != nil {
			var campoID pgtype.UUID
			_ = campoID.Scan(id) // o id veio do mapa de campos lido do banco
			vs = append(vs, valorNovo{CampoID: campoID, Valor: v})
		}
	}
	return vs, nil
}

// telefoneE164 normaliza o telefone para o campo Telefone: com + no início, o + e os dígitos; sem, 10 ou 11 dígitos
// (DDD e número do Brasil) ganham o +55. O resto não dá para normalizar.
func telefoneE164(s string) (string, bool) {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	d := b.String()
	switch {
	case strings.HasPrefix(strings.TrimSpace(s), "+"):
		d = "+" + d
	case len(d) == 10 || len(d) == 11:
		d = "+55" + d
	default:
		return "", false
	}
	if !telefoneValido.MatchString(d) {
		return "", false
	}
	return d, true
}

func valorDoCampo(p PerguntaFormulario, r resposta, c CampoPersonalizado) json.RawMessage {
	var v any
	switch c.Tipo {
	case tipoCampoListaSuspensa:
		if v = opcaoPorNome(c.Config, r.texto); v == "" {
			return nil // a opção saiu do campo depois de salvo o formulário
		}
	case tipoCampoEtiquetas:
		ids := make([]string, 0, len(r.opcoes))
		for _, o := range r.opcoes {
			if id := opcaoPorNome(c.Config, o); id != "" {
				ids = append(ids, id)
			}
		}
		v = ids
	case tipoCampoData:
		v = map[string]any{"data": r.data.Format(time.RFC3339), "comHora": false}
	case tipoCampoNumero:
		v = r.numero
	case tipoCampoPessoas:
		ids := make([]string, len(r.pessoas))
		for i, p := range r.pessoas {
			ids[i] = p.ID
		}
		v = ids
	case tipoCampoTexto, tipoCampoTextoLongo, tipoCampoEmail, tipoCampoTelefone, tipoCampoURL:
		v = textoDaResposta(p, r)
	default:
		return nil
	}
	b, _ := json.Marshal(v) // texto, número, slice ou mapa simples: não falha
	return b
}
