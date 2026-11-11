package conversa

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Critérios da spec 012 cobertos aqui: 1 a 7, 11 e 14 (número) na camada do caso de uso.

// aguardar põe a conversa na Fila com o aguardando_desde dado.
func (e escritorio) aguardar(t *testing.T, conversa pgtype.UUID, desde time.Time) {
	t.Helper()
	_, err := e.pool.Exec(t.Context(), `UPDATE conversas SET atendimento = 'aguardando_humano', motivo = 'pediu advogado',
		aguardando_desde = $3 WHERE tenant_id = $1 AND id = $2`, e.tenant, conversa, desde)
	if err != nil {
		t.Fatal(err)
	}
}

func (e escritorio) assumidaPor(t *testing.T, conversa, usuario pgtype.UUID) {
	t.Helper()
	_, err := e.pool.Exec(t.Context(), `UPDATE conversas SET atendimento = 'humano', assumida_por = $3
		WHERE tenant_id = $1 AND id = $2`, e.tenant, conversa, usuario)
	if err != nil {
		t.Fatal(err)
	}
}

func (e escritorio) noNumero(t *testing.T, conversa, numero pgtype.UUID) {
	t.Helper()
	if _, err := e.pool.Exec(t.Context(), `UPDATE conversas SET canal_whatsapp_id = $3 WHERE tenant_id = $1 AND id = $2`,
		e.tenant, conversa, numero); err != nil {
		t.Fatal(err)
	}
}

func previas(cs []Resumo) string {
	var p []string
	for _, c := range cs {
		p = append(p, c.Previa)
	}
	return strings.Join(p, " ")
}

// caixaDasAbas monta: f1 e f2 na Fila (f2 espera há mais tempo, apesar da mensagem mais nova), m1 da Ana,
// b1 da Bia e i1 e i2 com a IA.
func caixaDasAbas(t *testing.T) (escritorio, pgtype.UUID) {
	t.Helper()
	e := novoEscritorio(t, testebanco.Pool(t))
	for i, previa := range []string{"f1", "f2", "m1", "b1", "i1", "i2"} {
		e.receber(t, "whatsapp", fmt.Sprint("55119", i), previa, base.Add(time.Duration(i)*time.Minute))
	}
	ana, bia := e.atendente(t, "Ana"), e.atendente(t, "Bia")
	por := map[string]pgtype.UUID{}
	for _, c := range e.todas(t, Filtro{}) {
		por[c.Previa] = c.ID
	}
	e.aguardar(t, por["f1"], base.Add(time.Hour))
	e.aguardar(t, por["f2"], base.Add(30*time.Minute))
	e.assumidaPor(t, por["m1"], ana)
	e.assumidaPor(t, por["b1"], bia)
	return e, ana
}

func TestAbas_OrdemDeCada(t *testing.T) {
	e, ana := caixaDasAbas(t)
	casos := []struct{ aba, quero string }{
		{AbaFila, "f2 f1"},              // critério 2: quem espera há mais tempo primeiro
		{AbaMinhas, "m1"},               // critério 3: só as da Ana
		{AbaAutomatico, "i2 i1"},        // critério 4: com a IA, mais recente primeiro
		{AbaTodas, "i2 i1 b1 m1 f2 f1"}, // critério 5: tudo, mais recente primeiro
		{"", "i2 i1 b1 m1 f2 f1"},       // sem aba é Todas
	}
	for _, c := range casos {
		// Limite 1: o cursor de cada aba atravessa as páginas sem repetir nem perder conversa.
		if got := previas(e.todas(t, Filtro{Aba: c.aba, UsuarioID: ana, Limite: 1})); got != c.quero {
			t.Errorf("aba %q = %q, quero %q", c.aba, got, c.quero)
		}
	}
}

// Critério 2: o cliente que insiste não desce na fila. f2 escreve de novo, até pedindo para parar, e segue
// à frente de f1 porque aguardando_desde não muda.
func TestAbas_ClienteQueInsisteNaoDesceNaFila(t *testing.T) {
	e, ana := caixaDasAbas(t)
	e.receberTexto(t, "551191", "f2-de-novo", "alguém aí?")
	e.receberTexto(t, "551191", "f2-mais-uma", "me deixa em paz")
	fila := e.todas(t, Filtro{Aba: AbaFila, UsuarioID: ana})
	if got := previas(fila); got != "me deixa em paz f1" {
		t.Errorf("fila depois da insistência = %q, quero %q", got, "me deixa em paz f1")
	}
}

func TestAbas_FiltroForaDoContrato(t *testing.T) {
	e, ana := caixaDasAbas(t)
	vinteUma := make([]string, 21)
	for i := range vinteUma {
		vinteUma[i] = fmt.Sprint("e", i)
	}
	ruins := map[string]Filtro{
		"aba precisa (critério 6)":   {Aba: "precisa", UsuarioID: ana},
		"minhas sem usuário":         {Aba: AbaMinhas},
		"21 etiquetas (critério 11)": {Etiquetas: vinteUma},
		"etiqueta vazia":             {Etiquetas: []string{""}},
		"etiqueta com 41 caracteres": {Etiquetas: []string{strings.Repeat("é", 41)}},
	}
	for nome, f := range ruins {
		if _, err := ListarConversas(t.Context(), e.pool, e.tenant, f); !errors.Is(err, ErrFiltroInvalido) {
			t.Errorf("lista com %s = %v, quero ErrFiltroInvalido", nome, err)
		}
	}
	if _, err := ContarConversas(t.Context(), e.pool, e.tenant, Filtro{Etiquetas: vinteUma}); !errors.Is(err, ErrFiltroInvalido) {
		t.Errorf("contagem com 21 etiquetas = %v, quero ErrFiltroInvalido", err)
	}
}

func TestAbas_FiltroPorNumeroTiraOInstagram(t *testing.T) {
	e := novoEscritorio(t, testebanco.Pool(t))
	e.receber(t, "whatsapp", "551100", "n1", base)
	e.receber(t, "whatsapp", "551101", "n2", base.Add(time.Minute))
	e.receber(t, "instagram", "ig-1", "ig", base.Add(2*time.Minute))
	um, dois := e.numero(t), e.numero(t)
	for _, c := range e.todas(t, Filtro{Canal: "whatsapp"}) {
		e.noNumero(t, c.ID, map[string]pgtype.UUID{"n1": um, "n2": dois}[c.Previa])
	}
	// Critério 14: com o filtro de número, o Instagram some da lista.
	if got := previas(e.todas(t, Filtro{Numero: um})); got != "n1" {
		t.Errorf("número 1 = %q, quero n1", got)
	}
	if got := e.todas(t, Filtro{Numero: dois}); len(got) != 1 || got[0].CanalWhatsappID != dois {
		t.Errorf("número 2 = %+v, quero só n2 com o número dele", got)
	}
	if got := previas(e.todas(t, Filtro{})); got != "ig n2 n1" {
		t.Errorf("sem número = %q, quero as três", got)
	}
}

func TestContagem_CadaAbaBateComALista(t *testing.T) {
	e, ana := caixaDasAbas(t)
	um := e.numero(t)
	lista := e.todas(t, Filtro{})
	e.noNumero(t, lista[0].ID, um)
	e.noNumero(t, lista[4].ID, um)
	e.receber(t, "instagram", "ig-1", "bola", base.Add(time.Hour))
	e.marcar(t, lista[1].ID, base.Add(2*time.Hour)) // lida: sai do filtro de não lidas
	for _, c := range lista[:3] {
		if _, err := DefinirEtiquetas(t.Context(), e.pool, e.tenant, c.ID, []string{"civel", c.Previa}); err != nil {
			t.Fatal(err)
		}
	}
	filtros := []Filtro{
		{}, {Canal: "whatsapp"}, {Canal: "instagram"}, {SoNaoLidas: true}, {Numero: um},
		{Etiquetas: []string{"civel"}}, {Etiquetas: []string{"civel", "i2"}}, {Etiquetas: []string{"i2", "i1"}, ModoOu: true},
		{Numero: um, Etiquetas: []string{"civel"}, SoNaoLidas: true},
	}
	for _, f := range filtros {
		f.UsuarioID = ana
		conferirContagem(t, e, f)
	}
	// Critério 7: a busca não muda o número das abas.
	semBusca, _ := ContarConversas(t.Context(), e.pool, e.tenant, Filtro{UsuarioID: ana})
	comBusca, _ := ContarConversas(t.Context(), e.pool, e.tenant, Filtro{UsuarioID: ana, Busca: "bola"})
	if semBusca != comBusca || semBusca != (Contagem{Fila: 2, Minhas: 1, Automatico: 3, Todas: 7}) {
		t.Errorf("sem busca %+v, com busca %+v, quero fila 2, minhas 1, automático 3 e todas 7", semBusca, comBusca)
	}
}

func conferirContagem(t *testing.T, e escritorio, f Filtro) {
	t.Helper()
	c, err := ContarConversas(t.Context(), e.pool, e.tenant, f)
	if err != nil {
		t.Fatalf("contar %+v: %v", f, err)
	}
	for aba, contada := range map[string]int64{AbaFila: c.Fila, AbaMinhas: c.Minhas, AbaAutomatico: c.Automatico, AbaTodas: c.Todas} {
		f.Aba = aba
		if listada := int64(len(e.todas(t, f))); listada != contada {
			t.Errorf("filtro %+v: contagem = %d, lista = %d", f, contada, listada)
		}
	}
}
