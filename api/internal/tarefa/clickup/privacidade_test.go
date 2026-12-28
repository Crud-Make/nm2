package clickup_test

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup/clickupteste"
)

// Só o private=false explícito abre; recusa e campo ausente fecham, e token, limite e queda são erro.
func TestPrivacidade(t *testing.T) {
	srv := clickupteste.Novo(t)
	srv.Privar(clickup.TipoPasta, "8001")
	srv.SemCampoPrivado(clickup.TipoLista, "9101")
	srv.RecusarAcesso(clickup.TipoTarefa, "t1", http.StatusForbidden)
	srv.RecusarAcesso(clickup.TipoTarefa, "t2", http.StatusNotFound)
	srv.SoODeCimaPrivado(clickup.TipoTarefa, "t1a")
	srv.SoEfetivo(clickup.TipoTarefa, "t3", false)
	srv.SoEfetivo(clickup.TipoTarefa, "t4", true)
	c := srv.Cliente(clickupteste.Token)
	for _, caso := range []struct {
		tipo, id string
		quero    clickup.Acesso
	}{
		{clickup.TipoPasta, "8001", clickup.AcessoPrivado}, {clickup.TipoLista, "9101", clickup.AcessoNaoVerificado},
		{clickup.TipoTarefa, "t1", clickup.AcessoNaoVerificado}, {clickup.TipoTarefa, "t2", clickup.AcessoNaoVerificado},
		{clickup.TipoTarefa, "t1a", clickup.AcessoAberto}, {clickup.TipoLista, "9102", clickup.AcessoAberto},
		{clickup.TipoTarefa, "t3", clickup.AcessoAberto}, {clickup.TipoTarefa, "t4", clickup.AcessoNaoVerificado},
	} {
		igual(t, caso.tipo+" "+caso.id, deve(c.Privacidade(t.Context(), clickupteste.WorkspaceID, caso.tipo, caso.id))(t), caso.quero)
	}
	perguntar := func(c *clickup.Cliente) error {
		a, err := c.Privacidade(t.Context(), clickupteste.WorkspaceID, clickup.TipoLista, "9102")
		if a != clickup.AcessoNaoVerificado {
			t.Fatalf("com erro o acesso é %v, quer não verificado", a)
		}
		return err
	}
	if err := perguntar(srv.Cliente("pk_errado")); !errors.Is(err, clickup.ErrTokenInvalido) {
		t.Fatalf("token errado = %v", err)
	}
	srv.Falhar(http.StatusServiceUnavailable, 1)
	if err := perguntar(c); !errors.Is(err, clickup.ErrForaDoAr) {
		t.Fatalf("503 = %v", err)
	}
	srv.Limitar(time.Now().Add(time.Minute))
	if _, ok := errors.AsType[*clickup.ErrLimite](perguntar(srv.Cliente(clickupteste.Token))); !ok {
		t.Fatal("429 não virou ErrLimite")
	}
}

func TestTarefaPeloID(t *testing.T) {
	srv := clickupteste.Novo(t)
	c := srv.Cliente(clickupteste.Token)
	tf := deve(c.Tarefa(t.Context(), "t1a"))(t)
	igual(t, "pai", tf.Pai, "t1")
	igual(t, "lista", tf.Lista.ID, clickupteste.ListaID)
	igual(t, "pasta", tf.Pasta.ID, clickupteste.PastaID)
	igual(t, "espaço", tf.Espaco.ID, clickupteste.EspacoID)
	_, err := c.Tarefa(t.Context(), "nao-existe")
	if r, ok := errors.AsType[*clickup.ErrResposta](err); !ok || r.Status != http.StatusNotFound {
		t.Fatalf("tarefa que não existe = %v, quer 404", err)
	}
}
