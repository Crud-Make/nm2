package processos

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// registroDe roda uma ferramenta da equipe e devolve o que ficou no registro dela.
func registroDe(t *testing.T, e *Equipe, quem sessao.Identidade) equipe.Registro {
	t.Helper()
	var regs []equipe.Registro
	ctx := equipe.ComRegistro(t.Context(), func(_ context.Context, r equipe.Registro) { regs = append(regs, r) })
	_, err := e.ResponderEquipe(equipe.ComPortao(ctx, &equipe.Portao{Dominio: "processos", Teto: 3}),
		equipe.Pedido{Quem: quem, Agora: time.Now(), Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "pergunta"}}})
	if err != nil || len(regs) != 1 || regs[0].Resultado != equipe.ResultadoOk {
		t.Fatalf("registros = %+v, %v", regs, err)
	}
	return regs[0]
}

func alvoDe(tipo string, id pgtype.UUID) string {
	return `{"alvo":{"tipo":"` + tipo + `","id":"` + id.String() + `"}}`
}

// Spec 116, item 13: a leitura de um processo ou de um cliente só grava o ID dele, e mais nada; a de vários não é de ninguém.
func TestEquipe_RegistroDizDeQuem(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool, true)
	numero, _ := comPrazo(t, pool, e)
	var cliente pgtype.UUID
	scan(t, pool, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Rosa Quixaba') RETURNING id`, []any{e.tenant}, &cliente)
	doProcesso := alvoDe("processo", e.processo)
	quem := sessao.Identidade{TenantID: e.tenant, UsuarioID: e.usuario, Papel: sessao.Atendente}
	conferir := func(quando string, casos ...[3]string) {
		for _, c := range casos {
			f := iateste.Novo(iateste.Chamadas(ia.Chamada{ID: "c1", Nome: c[0], Entrada: json.RawMessage(c[1])}), iateste.Texto("pronto"))
			if r := registroDe(t, NovaEquipe(pool, f).ComRelatorio(usuario.New(pool).Nomes), quem); string(r.Parametros) != c[2] {
				t.Errorf("%s, %s %s: parâmetros %s, quer %s", quando, c[0], c[1], r.Parametros, c[2])
			}
		}
	}
	conferir("um processo", [3]string{BuscarProcessos.Nome, `{"busca":"` + numero + `"}`, doProcesso},
		[3]string{VerProcessoDaEquipe.Nome, `{"processo":"` + numero + `"}`, doProcesso},
		[3]string{ListarParados.Nome, `{}`, ""}, // tem andamento: nenhum está parado
		[3]string{VerDadosDoRelatorio.Nome, `{"alvo":"processo","busca":"` + numero + `"}`, doProcesso},
		[3]string{VerDadosDoRelatorio.Nome, `{"alvo":"cliente","busca":"Rosa Quixaba"}`, alvoDe("cliente", cliente)},
		[3]string{VerDadosDoRelatorio.Nome, `{"alvo":"operacao"}`, ""},
		[3]string{BuscarProcessos.Nome, `{"busca":"nada disso"}`, ""})
	parado := func(numero string) (id pgtype.UUID) {
		scan(t, pool, `INSERT INTO processos (tenant_id, numero_cnj, criado_em) VALUES ($1, $2, now() - interval '60 days') RETURNING id`, []any{e.tenant, numero}, &id)
		return id
	}
	conferir("um parado", [3]string{ListarParados.Nome, `{}`, alvoDe("processo", parado("00000027720268260100"))},
		[3]string{BuscarProcessos.Nome, `{"busca":"000000"}`, ""})
	parado("00000036220268260100")
	conferir("dois parados", [3]string{ListarParados.Nome, `{}`, ""})
}

type variosCalculos struct {
	*calculosFalso
	lista []motor.Calculo
}

func (v variosCalculos) Listar(context.Context, sessao.Identidade, motor.Filtro) ([]motor.Calculo, error) {
	return v.lista, nil
}

// O cálculo ligado a cliente e processo é do cliente; a lista só é de alguém quando todos são dele.
func TestCalculos_RegistroDizDeQuem(t *testing.T) {
	doProcesso, doCliente, solto := calculoDeExemplo(), calculoDeExemplo(), calculoDeExemplo()
	doCliente.ClienteID, solto.ProcessoID = pgtype.UUID{Bytes: [16]byte{7}, Valid: true}, pgtype.UUID{}
	ver := `{"calculoId":"` + idCalculo + `"}`
	for _, c := range []struct {
		nome, entrada string
		calculos      []motor.Calculo
		quer          string
	}{
		{VerCalculo.Nome, ver, []motor.Calculo{doProcesso}, alvoDe("processo", doProcesso.ProcessoID)},
		{VerCalculo.Nome, ver, []motor.Calculo{doCliente}, alvoDe("cliente", doCliente.ClienteID)},
		{VerCalculo.Nome, ver, []motor.Calculo{solto}, ""},
		{ListarCalculos.Nome, `{}`, []motor.Calculo{doCliente, doCliente}, alvoDe("cliente", doCliente.ClienteID)},
		{ListarCalculos.Nome, `{}`, []motor.Calculo{doCliente, doProcesso}, ""},
		{ListarCalculos.Nome, `{}`, []motor.Calculo{doProcesso, solto}, ""},
		{ListarCalculos.Nome, `{}`, []motor.Calculo{solto, doProcesso}, ""},
		{ListarCalculos.Nome, `{}`, nil, ""},
	} {
		s := variosCalculos{calculosFalso: &calculosFalso{}, lista: c.calculos}
		if len(c.calculos) > 0 {
			s.calculo = c.calculos[0]
		}
		f := iateste.Novo(iateste.Chamadas(chamada(c.nome, c.entrada)), iateste.Texto("pronto"))
		if r := registroDe(t, NovaEquipe(nil, f).ComCalculos(s), quemCalcula); string(r.Parametros) != c.quer {
			t.Errorf("%s de %d: parâmetros %s, quer %s", c.nome, len(c.calculos), r.Parametros, c.quer)
		}
	}
}
