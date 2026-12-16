package controladoria

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/datajud"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

type portaFalsa struct {
	achadas    []Pasta
	guardou    []pgtype.UUID
	pendencias []string
	vinculou   []pgtype.UUID
}

func (f *portaFalsa) BuscarPasta(context.Context, pgtype.UUID, string) ([]Pasta, error) {
	return f.achadas, nil
}
func (f *portaFalsa) CriarPasta(context.Context, sessao.Identidade, string, string) (pgtype.UUID, error) {
	return uuid(9), nil
}
func (f *portaFalsa) GuardarDocumento(_ context.Context, _ sessao.Identidade, c pgtype.UUID, _, _ string, _ []byte) error {
	f.guardou = append(f.guardou, c)
	return nil
}
func (f *portaFalsa) RegistrarPendencia(_ context.Context, _ sessao.Identidade, _ pgtype.UUID, tipo, _ string) error {
	f.pendencias = append(f.pendencias, tipo)
	return nil
}

func uuid(b byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{b}, Valid: true} }

func chamada(id, nome, entrada string) ia.Chamada {
	return ia.Chamada{ID: id, Nome: nome, Entrada: json.RawMessage(entrada)}
}

func rodar(t *testing.T, p *portaFalsa, cs ...ia.Chamada) {
	t.Helper()
	f := iateste.Novo(iateste.Chamadas(cs...), iateste.Texto("ok"))
	_, err := New(p, f).Lancar(t.Context(), equipe.Pedido{Agora: time.Now()}, Documento{Nome: "a.pdf", Dados: []byte("x")})
	if err != nil {
		t.Fatal(err)
	}
}

// Uma pasta achada: o documento vai para ela.
func TestLancar_GuardaNaPastaAchada(t *testing.T) {
	p := &portaFalsa{achadas: []Pasta{{ID: uuid(1), Nome: "Maria"}}}
	rodar(t, p, chamada("1", BuscarPasta.Nome, `{"termo":"Maria"}`),
		chamada("2", GuardarDocumentoNaPasta.Nome, `{"pastaId":"`+uuid(1).String()+`"}`))
	if len(p.guardou) != 1 || p.guardou[0] != uuid(1) {
		t.Errorf("guardou = %v", p.guardou)
	}
}

// Homônimo: o código recusa guardar; só a pendência passa. Pasta nunca vista também é recusada.
func TestLancar_HomonimoNaoGuarda(t *testing.T) {
	p := &portaFalsa{achadas: []Pasta{{ID: uuid(1)}, {ID: uuid(2)}}}
	rodar(t, p, chamada("1", BuscarPasta.Nome, `{"termo":"Maria"}`),
		chamada("2", GuardarDocumentoNaPasta.Nome, `{"pastaId":"`+uuid(1).String()+`"}`),
		chamada("3", GuardarDocumentoNaPasta.Nome, `{"pastaId":"`+uuid(7).String()+`"}`),
		chamada("4", RegistrarPendencia.Nome, `{"pastaId":"`+uuid(1).String()+`","tipo":"divergencia","texto":"homônimo"}`))
	if len(p.guardou) != 0 || len(p.pendencias) != 1 || p.pendencias[0] != "divergencia" {
		t.Errorf("guardou = %v, pendências = %v", p.guardou, p.pendencias)
	}
}

// Cliente inexistente: cria a pasta e guarda nela.
func TestLancar_CriaPasta(t *testing.T) {
	p := &portaFalsa{}
	rodar(t, p, chamada("1", BuscarPasta.Nome, `{"termo":"João"}`), chamada("2", CriarPasta.Nome, `{"nome":"João"}`),
		chamada("3", GuardarDocumentoNaPasta.Nome, `{"pastaId":"`+uuid(9).String()+`"}`))
	if len(p.guardou) != 1 || p.guardou[0] != uuid(9) {
		t.Errorf("guardou = %v", p.guardou)
	}
}

type datajudFalso struct{ numero string }

func (d *datajudFalso) Consultar(_ context.Context, n string, _ int) (datajud.Processo, error) {
	d.numero = n
	return datajud.Processo{Classe: "Procedimento Comum"}, nil
}

// A ferramenta do DataJud só existe ligada e repassa o número.
func TestLancar_ConsultaDatajud(t *testing.T) {
	d := &datajudFalso{}
	f := iateste.Novo(iateste.Chamadas(chamada("1", ConsultarProcessoDatajud.Nome, `{"numeroCnj":"0000001-02.2023.8.26.0100"}`)), iateste.Texto("ok"))
	if _, err := New(&portaFalsa{}, f).ComDatajud(d).ResponderEquipe(t.Context(), equipe.Pedido{Agora: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if d.numero != "0000001-02.2023.8.26.0100" {
		t.Errorf("numero = %q", d.numero)
	}
}

// O modelo criou a pasta mas não chamou guardar_documento_na_pasta: o documento vai para ela em código.
func TestLancar_GuardaEmCodigoSemAFerramenta(t *testing.T) {
	p := &portaFalsa{}
	rodar(t, p, chamada("1", CriarPasta.Nome, `{"nome":"Maria"}`))
	if len(p.guardou) != 1 || p.guardou[0] != uuid(9) {
		t.Errorf("guardou = %v", p.guardou)
	}
}
