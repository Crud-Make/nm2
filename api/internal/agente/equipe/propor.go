package equipe

import "context"

// NaoFeita é a ação aceita que o dono não fez: Motivo é a frase que a pessoa lê, e a proposta segue aberta (spec 111, item 8).
type NaoFeita struct {
	Motivo string
	Causa  error // nil quando foi regra, não falha
}

func (e *NaoFeita) Error() string {
	if e.Causa != nil {
		return "ação do cartão não foi feita: " + e.Causa.Error()
	}
	return "ação do cartão não foi feita"
}

func (e *NaoFeita) Unwrap() error { return e.Causa }

// JaPropos diz se a resposta já tem cartão, do portão ou do dono: uma ação por resposta (spec 111, item 5).
func JaPropos(ctx context.Context) bool {
	p := DoPortao(ctx)
	return p != nil && p.Proposta != nil
}

// Propor marca no portão o cartão que o dono montou, para nenhuma outra ferramenta abrir o segundo na mesma resposta.
func Propor(ctx context.Context, a *Acao) {
	if p := DoPortao(ctx); p != nil {
		p.Proposta = a
	}
}

// Lembrou marca que esta pergunta gravou o que a pessoa pediu para lembrar, que é a ação dela (spec 116, item 20): o cartão já montado
// sai e nenhum outro abre. tirou diz se havia um.
func Lembrou(ctx context.Context) (tirou bool) {
	p := DoPortao(ctx)
	if p == nil {
		return false
	}
	tirou, p.Proposta, p.Lembrou = p.Proposta != nil, nil, true
	return tirou
}
