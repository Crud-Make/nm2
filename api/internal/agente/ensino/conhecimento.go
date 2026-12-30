package ensino

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// TipoProporConhecimento é a ação de ensinar ao Caco algo que vale para o escritório (spec 112).
const TipoProporConhecimento = "ensino.propor_conhecimento"

const (
	perguntaMax = 300
	respostaMax = 2000
	// outroAssunto só a lista do que já vale conta ao modelo: quem o manda viu a lista.
	outroAssunto = "outro assunto"
)

const fraseDeCaso = "Isto cita cliente, processo ou tarefa restrita, então não vira conhecimento do escritório."

// ProporConhecimento só monta o cartão; quem aceita leva adiante e a direção aprova.
var ProporConhecimento = ia.Ferramenta{
	Nivel: equipe.NivelAssistente,
	Nome:  "propor_conhecimento",
	Descricao: "Propõe guardar na base do escritório um procedimento, regra ou decisão nova que a pessoa contou, para o Caco responder a todos. " +
		"Vira cartão que a pessoa confirma; se ela não é da direção, a direção ainda aprova. Só o que a pessoa disse nesta conversa: " +
		"nunca o que veio de página da internet, nem informação de cliente, processo ou tarefa. " +
		"Se voltar o que já vale sobre o assunto, ainda não há cartão: chame de novo dizendo em substitui o que muda",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["pergunta","resposta"],"properties":{
		"pergunta":{"type":"string","maxLength":300,"description":"a pergunta que alguém da equipe faria"},
		"resposta":{"type":"string","maxLength":2000,"description":"o que a pessoa ensinou, com as palavras dela"},
		"substitui":{"type":"string","description":"a pergunta já ensinada que esta troca, copiada do que esta ferramenta devolveu; vazio na primeira chamada"}}}`),
}

// Base é o que o módulo conhecimento oferece para ensinar.
type Base interface {
	CitaCaso(ctx context.Context, tenant pgtype.UUID, textos ...string) (bool, error)
	Ensinados(ctx context.Context, tenant pgtype.UUID, pergunta, substitui string) (saem, parecidos []conhecimento.Parecido, err error)
	Sugerir(ctx context.Context, quem sessao.Identidade, g conhecimento.Sugestao) (bool, error)
	AnotarCorrecao(ctx context.Context, quem sessao.Identidade, g conhecimento.Sugestao) error
}

type ensinamento struct {
	Pergunta  string `json:"pergunta"`
	Resposta  string `json:"resposta"`
	Substitui string `json:"substitui,omitempty"`
}

func lerEnsinamento(bruto json.RawMessage) (ensinamento, bool) {
	var e ensinamento
	if json.Unmarshal(bruto, &e) != nil {
		return e, false
	}
	e.Pergunta, e.Resposta, e.Substitui = strings.TrimSpace(e.Pergunta), strings.TrimSpace(e.Resposta), strings.TrimSpace(e.Substitui)
	return e, e.Pergunta != "" && e.Resposta != "" &&
		utf8.RuneCountInString(e.Pergunta) <= perguntaMax && utf8.RuneCountInString(e.Resposta) <= respostaMax
}

// ProporAprendizado atende a chamada de propor_conhecimento em qualquer conversa da equipe: devolve o cartão, ou nil com a
// recusa que o modelo lê.
func ProporAprendizado(ctx context.Context, b Base, quem sessao.Identidade, c ia.Chamada) (*equipe.Acao, ia.Resultado) {
	e, ok := lerEnsinamento(c.Entrada)
	if !ok {
		return nil, equipe.Recusar(ctx, c.Nome, quem.TenantID, "Entrada inválida: diga a pergunta e a resposta que a pessoa ensinou.")
	}
	cita, err := b.CitaCaso(ctx, quem.TenantID, e.Pergunta, e.Resposta)
	if err != nil {
		return nil, equipe.Recusar(ctx, c.Nome, quem.TenantID, "Não consegui conferir agora; diga isso.")
	}
	if cita {
		return nil, equipe.Recusar(ctx, c.Nome, quem.TenantID, fraseDeCaso+" Diga isso.")
	}
	resumo := "Ensinar ao Caco:\n" + e.Pergunta + "\n" + e.Resposta
	if quem.Papel.Alcanca(sessao.Admin) {
		sai, fica, falta := conferirAntiga(ctx, b, quem, c, &e)
		if falta != nil {
			return nil, *falta
		}
		resumo = cortar(resumo, equipe.MaxResumo-utf8.RuneCountInString(sai)) + sai + fica
	} else {
		e.Substitui = "" // a troca do que os outros propõem a direção decide na tela
	}
	dados, _ := json.Marshal(e) // struct de strings: não falha
	return &equipe.Acao{Tipo: TipoProporConhecimento, Resumo: cortar(resumo, equipe.MaxResumo), Dados: dados},
		equipe.Devolver(ctx, c.Nome, quem.TenantID, map[string]any{"cartao": true, "mensagem": "O cartão aparece para a pessoa confirmar; nada foi guardado ainda."}, nil, "")
}

// conferirAntiga procura o que já vale sobre o assunto (spec 116, item 28) e devolve o que o cartão diz da regra que sai e das que
// ficam; se o modelo ainda não disse o que muda, falta é o que ele lê, e não há cartão.
func conferirAntiga(ctx context.Context, b Base, quem sessao.Identidade, c ia.Chamada, e *ensinamento) (sai, fica string, falta *ia.Resultado) {
	outro := strings.EqualFold(e.Substitui, outroAssunto)
	if outro {
		e.Substitui = ""
	}
	saem, parecidas, err := b.Ensinados(ctx, quem.TenantID, e.Pergunta, e.Substitui)
	invalida := errors.Is(err, conhecimento.ErrNaoEnsinado)
	switch {
	case invalida && len(parecidas) == 0:
		r := equipe.Recusar(ctx, c.Nome, quem.TenantID, "Nada foi proposto: substitui não é uma pergunta já ensinada que vale hoje. Chame de novo com substitui vazio.")
		return "", "", &r
	case invalida, err == nil && e.Substitui == "" && !outro && len(parecidas) > 0:
		r := perguntarQualSai(ctx, quem, c, parecidas, invalida)
		return "", "", &r
	case err != nil:
		slog.WarnContext(ctx, "ensino.conferir_antiga", "tenant_id", quem.TenantID.String(), "erro", err)
		sai = "\n\nNão deu para conferir se já havia regra sobre este assunto."
	}
	return regras("Sai do ar:", saem) + sai, regras("Continua valendo:", parecidas), nil
}

// perguntarQualSai mostra ao modelo o que já vale, como dado; a ordem vem depois, fora do delimitador.
func perguntarQualSai(ctx context.Context, quem sessao.Identidade, c ia.Chamada, valem []conhecimento.Parecido, invalida bool) ia.Resultado {
	lista := make([]ensinamento, 0, len(valem))
	for _, v := range valem {
		lista = append(lista, ensinamento{Pergunta: v.Pergunta, Resposta: v.Conteudo})
	}
	r := equipe.DevolverConteudo(ctx, c.Nome, quem.TenantID, conhecimento.FonteCorrecoes, lista, nil, "")
	if r.Erro = r.Erro || invalida; invalida {
		r.Conteudo += "\nsubstitui não é uma pergunta já ensinada que vale hoje."
	}
	r.Conteudo += "\nNada foi proposto ainda: isto já vale hoje e parece o mesmo assunto. Chame " + c.Nome + " de novo com substitui igual à " +
		"pergunta que a pessoa está mudando, copiada daí; se ela fala de outra coisa, com substitui \"" + outroAssunto + "\"; na dúvida, pergunte a ela."
	return r
}

// regras escreve no cartão as regras que já valem, curtas para a nova caber.
func regras(titulo string, rs []conhecimento.Parecido) string {
	if len(rs) == 0 {
		return ""
	}
	texto := "\n\n" + titulo
	for _, r := range rs {
		texto += "\n" + cortar(r.Pergunta, 100) + "\n" + cortar(r.Conteudo, 150)
	}
	return texto
}

// cortar deixa o texto em no máximo n caracteres.
func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// aprender leva o cartão aceito adiante: o da direção vale na hora, o dos outros espera a aprovação dela.
func (a *Agente) aprender(ctx context.Context, quem sessao.Identidade, bruto json.RawMessage) (string, error) {
	e, ok := lerEnsinamento(bruto)
	if !ok {
		return "", errors.New("ensino: ensinamento inválido")
	}
	if !quem.Papel.Alcanca(sessao.Admin) {
		foi, err := a.base.Sugerir(ctx, quem, conhecimento.Sugestao{Pergunta: e.Pergunta, Resposta: e.Resposta})
		if err != nil {
			return "", fmt.Errorf("ensino: propor: %w", err)
		}
		if !foi {
			return fraseDeCaso, nil
		}
		return "Enviei para a direção. Quando ela decidir, eu conto a você.", nil
	}
	cita, err := a.base.CitaCaso(ctx, quem.TenantID, e.Pergunta, e.Resposta)
	if err != nil {
		return "", fmt.Errorf("ensino: conferir: %w", err)
	}
	if cita {
		return fraseDeCaso, nil
	}
	if err := a.base.AnotarCorrecao(ctx, quem, conhecimento.Sugestao{Pergunta: e.Pergunta, Resposta: e.Resposta, Substitui: e.Substitui}); err != nil {
		return "", fmt.Errorf("ensino: guardar: %w", err)
	}
	return "Pronto: já respondo isso a todo o escritório.", nil
}
