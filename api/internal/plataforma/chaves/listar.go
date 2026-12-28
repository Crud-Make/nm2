package chaves

import (
	"context"
	"time"
)

// Estados da chave que vêm da última chamada real ao provedor.
const (
	estadoInvalida   = "invalida"
	estadoSemCredito = "sem_credito"
)

// Estado é o schema ChavePlataforma do contrato; nunca leva a chave, só os 4 últimos caracteres.
type Estado struct {
	Provedor   Provedor   `json:"provedor"`
	Estado     string     `json:"estado"`
	Origem     Origem     `json:"origem"`
	Final      string     `json:"final,omitempty"`
	TrocadaPor string     `json:"trocadaPor,omitempty"`
	TrocadaEm  *time.Time `json:"trocadaEm,omitempty"`
}

// Listar lê o banco agora (sem o cache), para a tela mostrar a troca recém-feita em outro processo (cenário 1).
func (m *Modulo) Listar(ctx context.Context) ([]Estado, error) {
	uso, err := m.fonte.lerAgora(ctx)
	if err != nil {
		return nil, err
	}
	itens := make([]Estado, 0, len(provedores))
	for _, p := range provedores {
		itens = append(itens, m.estado(p, uso[p]))
	}
	return itens, nil
}

func (m *Modulo) estadoDe(ctx context.Context, p Provedor) Estado {
	return m.estado(p, m.fonte.atual(ctx)[p])
}

func (m *Modulo) estado(p Provedor, u emUso) Estado {
	e := Estado{Provedor: p, Estado: "configurada", Origem: u.origem}
	if u.chave == "" {
		e.Estado = "faltando"
		return e
	}
	if problema := m.fonte.problemaDe(p); problema != "" {
		e.Estado = problema
	}
	e.Final = final(u.chave)
	if u.origem == Tela {
		e.TrocadaPor, e.TrocadaEm = u.trocadaPor, &u.trocadaEm
	}
	return e
}

// final são os 4 últimos caracteres, o único pedaço da chave que sai do servidor.
func final(chave string) string {
	r := []rune(chave)
	return string(r[max(0, len(r)-4):])
}
