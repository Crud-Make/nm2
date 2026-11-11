package temporeal

import (
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Decisão 016: o hub conta streams por usuário, avisa a entrada e a saída de online e isola o tenant.
func TestPresenca_OnlineEAvisos(t *testing.T) {
	h, err := New("postgres://teste.invalid/nm")
	if err != nil {
		t.Fatal(err)
	}
	ta, tb := idDe(0xa), idDe(0xb)
	ana, bia := idDe(0xa1), idDe(0xa2)
	observador, sairObs := h.Assinar(ta, pgtype.UUID{})
	defer sairObs()
	doB, sairB := h.Assinar(tb, pgtype.UUID{})
	defer sairB()
	_, fechar1 := h.Assinar(ta, ana)
	_, fechar2 := h.Assinar(ta, ana)
	_, fecharBia := h.Assinar(ta, bia)
	defer fecharBia()
	if got := h.Online(ta); len(got) != 2 || len(h.Online(tb)) != 0 {
		t.Fatalf("online A = %v, B = %v", got, h.Online(tb))
	}
	esperar(t, observador, Aviso{TenantID: ta, Tipo: TipoPresenca, UsuarioID: ana})
	esperar(t, observador, Aviso{TenantID: ta, Tipo: TipoPresenca, UsuarioID: bia})
	fechar1()
	fechar1() // cancelar duas vezes não desconta duas vezes
	if len(h.Online(ta)) != 2 {
		t.Fatal("ana ainda tem um stream e precisa seguir online")
	}
	fechar2()
	esperar(t, observador, Aviso{TenantID: ta, Tipo: TipoPresenca, UsuarioID: ana})
	if got := h.Online(ta); len(got) != 1 || got[0] != bia {
		t.Fatalf("online depois da saída = %v", got)
	}
	h.Publicar(Aviso{TenantID: ta, ConversaID: idDe(0xc1), Tipo: "chat.digitando", UsuarioID: bia})
	esperar(t, observador, Aviso{TenantID: ta, ConversaID: idDe(0xc1), Tipo: "chat.digitando", UsuarioID: bia})
	if len(doB) != 0 {
		t.Errorf("o tenant B recebeu %d avisos do A", len(doB))
	}
}

func idDe(n byte) pgtype.UUID {
	var u pgtype.UUID
	u.Bytes[15], u.Valid = n, true
	return u
}

func esperar(t *testing.T, avisos <-chan Aviso, quero Aviso) {
	t.Helper()
	select {
	case a := <-avisos:
		if a != quero {
			t.Fatalf("aviso = %+v, quero %+v", a, quero)
		}
	default:
		t.Fatalf("nenhum aviso; quero %+v", quero)
	}
}
