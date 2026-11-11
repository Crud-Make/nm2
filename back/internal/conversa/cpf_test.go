package conversa

import (
	"bytes"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/back/internal/plataforma/testebanco"
)

// Spec 026, cenários 12, 13, 14 e 23 do lado da conversa.

const cpfCerto, cpfErrado = "529.982.247-25", "111.444.777-35"

func chaveCPF(t *testing.T) contato.ChaveCPF {
	t.Helper()
	k, err := contato.NovaChaveCPF(base64.StdEncoding.EncodeToString(bytes.Repeat([]byte("c"), 32)))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// comCPF abre uma conversa cujo contato tem o CPF cadastrado; cpf vazio deixa o contato sem CPF.
func (e escritorio) comCPF(t *testing.T, numero, cpf string) pgtype.UUID {
	t.Helper()
	conversa := e.comIA(t, numero)
	if cpf == "" {
		return conversa
	}
	var contatoID pgtype.UUID
	if err := e.pool.QueryRow(t.Context(), `SELECT contato_id FROM conversas WHERE id = $1`, conversa).Scan(&contatoID); err != nil {
		t.Fatal(err)
	}
	if _, err := contato.DefinirCPF(t.Context(), e.pool, chaveCPF(t), e.tenant, contatoID, cpf); err != nil {
		t.Fatal(err)
	}
	return conversa
}

func (e escritorio) confirmar(t *testing.T, conversa pgtype.UUID, cpf string) string {
	t.Helper()
	r, err := ConfirmarCPF(t.Context(), e.pool, chaveCPF(t), e.tenant, conversa, cpf)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestConfirmarCPF_CertoConfirma30Dias(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	conversa := e.comCPF(t, "5511970260001", cpfCerto)
	if d, err := ContatoDaConsulta(t.Context(), pool, e.tenant, conversa); err != nil || d.Confirmado || !d.TemCPF {
		t.Fatalf("antes de confirmar = %+v, %v; quero com CPF e não confirmada", d, err)
	}
	if r := e.confirmar(t, conversa, cpfErrado); r != CPFNaoConfere {
		t.Errorf("1ª errada = %s, quero %s", r, CPFNaoConfere)
	}
	if r := e.confirmar(t, conversa, "52998224725"); r != CPFConfirmado {
		t.Fatalf("certo sem pontuação = %s, quero %s", r, CPFConfirmado)
	}
	var dias, tentativas int
	err := pool.QueryRow(t.Context(), `SELECT round(extract(epoch FROM cpf_confirmado_ate - now()) / 86400), tentativas_cpf
		FROM conversas WHERE id = $1`, conversa).Scan(&dias, &tentativas)
	if err != nil || dias != 30 || tentativas != 0 {
		t.Errorf("confirmada por %d dias com %d tentativas (%v), quero 30 e 0", dias, tentativas, err)
	}
	if d, err := ContatoDaConsulta(t.Context(), pool, e.tenant, conversa); err != nil || !d.Confirmado {
		t.Errorf("depois de confirmar = %+v, %v; quero confirmada", d, err)
	}
	if r := e.confirmar(t, conversa, cpfCerto); r != CPFConfirmado {
		t.Fatalf("repetir o certo = %s, quero %s", r, CPFConfirmado)
	}
	if n := testebanco.Eventos(t, pool, e.tenant, EventoCPFConfirmado); n != 1 {
		t.Errorf("eventos %s no barramento = %d, quero 1 (a errada e a repetida não publicam)", EventoCPFConfirmado, n)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE conversas SET cpf_confirmado_ate = now() - interval '1 second' WHERE id = $1`, conversa); err != nil {
		t.Fatal(err)
	}
	if d, _ := ContatoDaConsulta(t.Context(), pool, e.tenant, conversa); d.Confirmado {
		t.Error("confirmação vencida ainda vale, quero pedir o CPF de novo")
	}
}

func TestConfirmarCPF_TerceiraErradaBloqueiaODia(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	conversa := e.comCPF(t, "5511970260002", cpfCerto)
	for i, quero := range []string{CPFNaoConfere, CPFNaoConfere, CPFBloqueadoHoje, CPFBloqueadoHoje} {
		if r := e.confirmar(t, conversa, cpfErrado); r != quero {
			t.Errorf("tentativa %d = %s, quero %s", i+1, r, quero)
		}
	}
	if r := e.confirmar(t, conversa, cpfCerto); r != CPFBloqueadoHoje {
		t.Errorf("certo depois do bloqueio = %s, quero %s no mesmo dia", r, CPFBloqueadoHoje)
	}
	if d, err := ContatoDaConsulta(t.Context(), pool, e.tenant, conversa); err != nil || !d.Bloqueado {
		t.Errorf("consulta depois do bloqueio = %+v, %v; quero bloqueada", d, err)
	}
	if _, err := pool.Exec(t.Context(), `UPDATE conversas SET cpf_bloqueado_ate = now() - interval '1 second' WHERE id = $1`, conversa); err != nil {
		t.Fatal(err)
	}
	if r := e.confirmar(t, conversa, cpfCerto); r != CPFConfirmado {
		t.Errorf("no dia seguinte = %s, quero %s", r, CPFConfirmado)
	}
}

// Seis tentativas erradas ao mesmo tempo: só 2 "não confere" antes do bloqueio, pela soma em update condicional.
func TestConfirmarCPF_TentativasConcorrentesNaoPassamDe3(t *testing.T) {
	pool := testebanco.Pool(t)
	e := novoEscritorio(t, pool)
	conversa, k := e.comCPF(t, "5511970260003", cpfCerto), chaveCPF(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	contagem := map[string]int{}
	for range 6 {
		wg.Go(func() {
			r, err := ConfirmarCPF(t.Context(), pool, k, e.tenant, conversa, cpfErrado)
			if err != nil {
				t.Error(err)
			}
			mu.Lock()
			contagem[r]++
			mu.Unlock()
		})
	}
	wg.Wait()
	if contagem[CPFNaoConfere] != 2 || contagem[CPFBloqueadoHoje] != 4 {
		t.Errorf("resultados = %v, quero 2 nao_confere e 4 bloqueado_hoje", contagem)
	}
}

func TestConfirmarCPF_SemCPFEOutroTenant(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	semCPF := e.comCPF(t, "5511970260004", "")
	if r := e.confirmar(t, semCPF, cpfCerto); r != CPFSemCadastro {
		t.Errorf("contato sem CPF = %s, quero %s", r, CPFSemCadastro)
	}
	if d, err := ContatoDaConsulta(t.Context(), pool, e.tenant, semCPF); err != nil || d.TemCPF {
		t.Errorf("consulta do contato sem CPF = %+v, %v; quero sem CPF", d, err)
	}
	conversa := e.comCPF(t, "5511970260005", cpfCerto)
	if _, err := ConfirmarCPF(t.Context(), pool, chaveCPF(t), outro.tenant, conversa, cpfCerto); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("B confirmando conversa de A = %v, quero ErrNaoEncontrada", err)
	}
	if _, err := ContatoDaConsulta(t.Context(), pool, outro.tenant, conversa); !errors.Is(err, ErrNaoEncontrada) {
		t.Errorf("B lendo a confirmação de A = %v, quero ErrNaoEncontrada", err)
	}
}

func TestConfirmarCPF_Rota(t *testing.T) {
	pool := testebanco.Pool(t)
	e, outro := novoEscritorio(t, pool), novoEscritorio(t, pool)
	conversa := e.comCPF(t, "5511970260006", cpfCerto)
	s := sessoesFalsas{}
	c := caixaDeTeste{h: servidor.New(pool, "teste", RotasCPF(s, pool, chaveCPF(t))...), sessao: s}
	c.logar("ana", e, e.atendente(t, "Ana"))
	c.logar("intruso", outro, outro.atendente(t, "Zé"))
	caminho := "/v1/conversas/" + conversa.String() + "/cpf"
	for _, p := range []struct {
		token, corpo string
		quero        int
	}{
		{"", `{"cpf":"x"}`, 401}, {"intruso", `{"cpf":"x"}`, 404}, {"ana", `{"cpf":""}`, 400},
		{"ana", `{"cpf":"x","outro":1}`, 400}, {"ana", `{"cpf":"` + strings.Repeat("1", corpoMaxCPF) + `"}`, 413},
	} {
		if st, _ := c.pedirCom(t, p.token, http.MethodPost, caminho, p.corpo); st != p.quero {
			t.Errorf("POST como %q = %d, quero %d", p.token, st, p.quero)
		}
	}
	if st, corpo := c.pedirCom(t, "ana", http.MethodPost, caminho, `{"cpf":"`+cpfErrado+`"}`); st != 200 || corpo["resultado"] != CPFNaoConfere {
		t.Errorf("errado = %d %v, quero nao_confere", st, corpo)
	}
	if st, corpo := c.pedirCom(t, "ana", http.MethodPost, caminho, `{"cpf":"`+cpfCerto+`"}`); st != 200 || corpo["resultado"] != CPFConfirmado {
		t.Errorf("certo = %d %v, quero confirmado", st, corpo)
	}
}
