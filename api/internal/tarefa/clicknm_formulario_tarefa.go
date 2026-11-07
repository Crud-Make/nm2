package tarefa

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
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
	}
	return r.texto
}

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
			if r, ok := rs[p.ID]; ok {
				bloco("titulo", p.Titulo)
				bloco("paragrafo", textoDaResposta(p, r))
			}
		}
	}
	if len(blocos) == 0 {
		return nil
	}
	b, _ := json.Marshal(DescricaoRica{Blocos: blocos}) // struct só com texto: não falha
	return b
}

// valoresDoEnvio converte as respostas de destino campo:<id> no valor do campo; campo que saiu da lista ou mudou de
// tipo desde que o formulário foi salvo fica de fora (a resposta continua na descrição, se ela vai para lá).
func valoresDoEnvio(f formularioPublicado, rs map[string]resposta, campos map[string]CampoPersonalizado) []valorNovo {
	var vs []valorNovo
	for _, p := range f.perguntas {
		id, ehCampo := strings.CutPrefix(p.Destino, prefixoCampo)
		r, respondida := rs[p.ID]
		c, existe := campos[id]
		if !ehCampo || !respondida || !existe {
			continue
		}
		if v := valorDoCampo(p, r, c); v != nil {
			var campoID pgtype.UUID
			_ = campoID.Scan(id) // o id veio do mapa de campos lido do banco
			vs = append(vs, valorNovo{CampoID: campoID, Valor: v})
		}
	}
	return vs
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
	case tipoCampoTexto, tipoCampoTextoLongo, tipoCampoEmail, tipoCampoTelefone, tipoCampoURL:
		v = textoDaResposta(p, r)
	default:
		return nil
	}
	b, _ := json.Marshal(v) // texto, número, slice ou mapa simples: não falha
	return b
}
