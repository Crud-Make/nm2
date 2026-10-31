package eventos

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5"
)

// NaTransacao roda dentro do Publicar porque a spec 043 (cenário 5) exige as specs 017 e 018 iguais, e os testes
// delas leem a entrega logo depois do caso de uso, sem worker: exceção ao job do cenário 3, só para assinante que
// grava a própria fila sem chamada externa. Esses assinantes se registram no init do módulo que publica, porque
// aqueles testes rodam sem o main.
type NaTransacao func(ctx context.Context, tx pgx.Tx, r Recebido) error

// EmJob roda num job eventos.entregar próprio, com retry do River (cenário 3); recebe o evento sem Extra.
type EmJob func(ctx context.Context, r Recebido) error

type assinante struct {
	nome  string
	emJob EmJob
	naTx  NaTransacao
}

var registro = struct {
	sync.RWMutex
	declarados map[Nome]bool
	assinantes map[Nome][]assinante
}{declarados: map[Nome]bool{}, assinantes: map[Nome][]assinante{}}

// Declarar registra o nome de um evento que o módulo publica; o teste do cenário 7 confere o contrato contra eles.
// Nome fora do padrão é erro de programação e para o processo na subida.
func Declarar(nome string) Nome {
	if !padraoNome.MatchString(nome) {
		panic(fmt.Sprintf("evento %q fora de entidade.fato.vN", nome))
	}
	registro.Lock()
	defer registro.Unlock()
	registro.declarados[Nome(nome)] = true
	return Nome(nome)
}

// Assinar liga um assinante em job ao evento; chamado no main antes de subir. O nome do assinante é a chave de
// idempotência da entrega, junto do id do evento (cenário 11).
func Assinar(evento Nome, nome string, a EmJob) { assinar(evento, assinante{nome: nome, emJob: a}) }

// AssinarNaTransacao liga um assinante que roda na transação de quem publica (veja NaTransacao).
func AssinarNaTransacao(evento Nome, nome string, a NaTransacao) {
	assinar(evento, assinante{nome: nome, naTx: a})
}

func assinar(evento Nome, a assinante) {
	registro.Lock()
	defer registro.Unlock()
	registro.assinantes[evento] = append(registro.assinantes[evento], a)
}

// Declarados lista os eventos declarados, em ordem.
func Declarados() []Nome {
	registro.RLock()
	defer registro.RUnlock()
	return ordenados(registro.declarados)
}

// Assinados lista os eventos com ao menos um assinante, em ordem.
func Assinados() []Nome {
	registro.RLock()
	defer registro.RUnlock()
	m := map[Nome]bool{}
	for n := range registro.assinantes {
		m[n] = true
	}
	return ordenados(m)
}

func ordenados(m map[Nome]bool) []Nome {
	lista := make([]Nome, 0, len(m))
	for n := range m {
		lista = append(lista, n)
	}
	slices.Sort(lista)
	return lista
}

func assinantesDe(evento Nome) []assinante {
	registro.RLock()
	defer registro.RUnlock()
	return slices.Clone(registro.assinantes[evento])
}
