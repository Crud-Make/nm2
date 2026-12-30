package controladoria

import (
	"context"
	"encoding/json"
	"strings"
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
	arquivadas []Pasta
	parecidas  []Pasta
	guardou    []pgtype.UUID
	pendencias []string
	vinculou   []pgtype.UUID
	criadas    int
}

func (f *portaFalsa) BuscarPasta(context.Context, pgtype.UUID, string) (Achado, error) {
	return Achado{Pastas: f.achadas, Arquivadas: f.arquivadas, Parecidas: f.parecidas}, nil
}
func (f *portaFalsa) CriarPasta(context.Context, sessao.Identidade, string, string) (pgtype.UUID, error) {
	f.criadas++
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
	ctx := equipe.ComPortao(t.Context(), &equipe.Portao{Teto: equipe.NivelExecutivo}) // estes testes são do dono executando
	_, err := New(p, f).Lancar(ctx, equipe.Pedido{Agora: time.Now()}, Documento{Nome: "a.pdf", Dados: []byte("x")})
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

// Teto padrão (2): criar_pasta vira proposta com o roteiro até ela e nada é gravado; o documento não vai sozinho, nem na
// proposta nem no aceite dela, e a resposta diz que ele ficou de fora.
func TestLancar_TetoPadraoViraProposta(t *testing.T) {
	p := &portaFalsa{}
	f := iateste.Novo(iateste.Chamadas(chamada("1", BuscarPasta.Nome, `{"termo":"João"}`), chamada("2", CriarPasta.Nome, `{"nome":"João"}`)), iateste.Texto("ok"))
	pt := &equipe.Portao{Dominio: "controladoria", Teto: equipe.TetoPadrao, Anexo: &equipe.Anexo{FonteID: "f1", Nome: "a.pdf"}}
	resp, err := New(p, f).Lancar(equipe.ComPortao(t.Context(), pt), equipe.Pedido{Agora: time.Now(), ClienteID: uuid(3)},
		Documento{Nome: "a.pdf", Dados: []byte("x")})
	if err != nil {
		t.Fatal(err)
	}
	if p.criadas != 0 || len(p.guardou) != 0 || pt.Proposta == nil || pt.Proposta.Tipo != "controladoria"+equipe.SepNivel+CriarPasta.Nome {
		t.Fatalf("criadas = %d, guardou = %v, proposta = %+v", p.criadas, p.guardou, pt.Proposta)
	}
	var r equipe.Roteiro
	if json.Unmarshal(pt.Proposta.Dados, &r) != nil || len(r.Chamadas) != 2 || r.Chamadas[1].Nome != CriarPasta.Nome {
		t.Fatalf("roteiro = %s", pt.Proposta.Dados)
	}
	aceite := &equipe.Portao{Dominio: "controladoria", Teto: equipe.TetoPadrao, Liberada: CriarPasta.Nome, Anexo: r.Anexo,
		Modelo: &equipe.Roteirizado{Chamadas: r.Chamadas, Texto: "Feito."}}
	aceita, err := New(p, nil).ResponderEquipe(equipe.ComPortao(t.Context(), aceite), equipe.Pedido{Agora: time.Now(), ClienteID: uuid(3)})
	if err != nil || p.criadas != 1 || len(p.guardou) != 0 {
		t.Fatalf("aceite: criadas = %d, guardou = %v, %v", p.criadas, p.guardou, err)
	}
	const aviso = `O documento "a.pdf" ainda não está na pasta do cliente: é só pedir para guardar.`
	if resp.Aviso != aviso || resp.Texto != "ok\n\n"+aviso || aceita.Aviso != aviso || aceita.Texto != "Feito.\n\n"+aviso {
		t.Errorf("sem dizer que o documento ficou de fora: %q, no aceite %q", resp.Texto, aceita.Texto)
	}
}

// Só pasta arquivada: o modelo sabe que ela existe, sem o id, e o documento dela não cai na pasta aberta na tela.
func TestLancar_PastaArquivadaNaoSeUsa(t *testing.T) {
	p := &portaFalsa{arquivadas: []Pasta{{Nome: "Maria", CPF: "123"}}}
	f := iateste.Novo(iateste.Chamadas(chamada("1", BuscarPasta.Nome, `{"termo":"Maria"}`)), iateste.Texto("ok"))
	ctx := equipe.ComPortao(t.Context(), &equipe.Portao{Teto: equipe.NivelExecutivo})
	if _, err := New(p, f).Lancar(ctx, equipe.Pedido{Agora: time.Now(), ClienteID: uuid(3)}, Documento{Nome: "a.pdf", Dados: []byte("x")}); err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	if r := ms[len(ms)-1].Resultados[0].Conteudo; !strings.Contains(r, `"arquivadas":[{"nome":"Maria","cpf":"123"}]`) {
		t.Errorf("resultado = %s", r)
	}
	if len(p.guardou) != 0 {
		t.Errorf("documento da pasta arquivada foi para %v", p.guardou)
	}
}

// Spec 115, item 13b: a pasta de nome parecido vira pergunta. Ela chega ao modelo sem id, a ação com um id qualquer é recusada e
// o documento não vai para a pasta aberta na tela, que é de outro cliente.
func TestLancar_PastaParecidaNaoSeUsa(t *testing.T) {
	p := &portaFalsa{parecidas: []Pasta{{Nome: "Maria Umbuzeiro"}}}
	f := iateste.Novo(iateste.Chamadas(chamada("1", BuscarPasta.Nome, `{"termo":"Umbuseiro"}`)),
		iateste.Chamadas(chamada("2", RegistrarPendencia.Nome, `{"pastaId":"`+uuid(5).String()+`","tipo":"divergencia","texto":"x"}`)), iateste.Texto("ok"))
	ctx := equipe.ComPortao(t.Context(), &equipe.Portao{Teto: equipe.NivelExecutivo})
	if _, err := New(p, f).Lancar(ctx, equipe.Pedido{Agora: time.Now(), ClienteID: uuid(3)}, Documento{Nome: "a.pdf", Dados: []byte("x")}); err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	if r := ms[len(ms)-1].Resultados[0].Conteudo; !strings.Contains(r, `"parecidas":[{"nome":"Maria Umbuzeiro"}]`) {
		t.Errorf("resultado = %s", r)
	}
	if len(p.guardou) != 0 || len(p.pendencias) != 0 {
		t.Errorf("agiu na parecida: documento em %v, pendências %v", p.guardou, p.pendencias)
	}
	if !strings.Contains(BuscarPasta.Descricao, "pergunte à pessoa se é aquela antes de propor qualquer ação") {
		t.Error("a ferramenta não manda perguntar:", BuscarPasta.Descricao)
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

func (f *portaFalsa) LerAnexo(context.Context, pgtype.UUID, string) ([]byte, error) {
	return []byte("pdf"), nil
}

// Teto 2: guardar_documento_na_pasta vira cartão com a referência do anexo; o aceite (liberada + anexo) guarda o
// documento lido da base, sem binário no rascunho (spec 092).
func TestLancar_AnexoNoCartaoEAceiteGuarda(t *testing.T) {
	p := &portaFalsa{achadas: []Pasta{{ID: uuid(1), Nome: "Maria"}}}
	cs := []ia.Chamada{chamada("1", BuscarPasta.Nome, `{"termo":"Maria"}`),
		chamada("2", GuardarDocumentoNaPasta.Nome, `{"pastaId":"`+uuid(1).String()+`"}`)}
	anexo := &equipe.Anexo{FonteID: "f1", Nome: "a.pdf"}
	pt := &equipe.Portao{Dominio: "controladoria", Teto: equipe.TetoPadrao, Anexo: anexo}
	f := iateste.Novo(iateste.Chamadas(cs...), iateste.Texto("ok"))
	if resp, err := New(p, f).Lancar(equipe.ComPortao(t.Context(), pt), equipe.Pedido{Agora: time.Now()}, Documento{Nome: "a.pdf", Dados: []byte("x")}); err != nil || resp.Aviso != "" {
		t.Fatalf("aviso com o cartão de guardar = %q, %v", resp.Aviso, err)
	}
	var r equipe.Roteiro
	if len(p.guardou) != 0 || pt.Proposta == nil || json.Unmarshal(pt.Proposta.Dados, &r) != nil || r.Anexo == nil || r.Anexo.FonteID != "f1" {
		t.Fatalf("guardou = %v, proposta = %+v", p.guardou, pt.Proposta)
	}
	aceite := &equipe.Portao{Dominio: "controladoria", Teto: equipe.TetoPadrao, Liberada: GuardarDocumentoNaPasta.Nome,
		Anexo: r.Anexo, Modelo: &equipe.Roteirizado{Chamadas: r.Chamadas, Texto: "Feito."}}
	if resp, err := New(p, nil).ResponderEquipe(equipe.ComPortao(t.Context(), aceite), equipe.Pedido{Agora: time.Now()}); err != nil || resp.Aviso != "" {
		t.Fatalf("aviso com o documento guardado = %q, %v", resp.Aviso, err)
	}
	if len(p.guardou) != 1 || p.guardou[0] != uuid(1) {
		t.Errorf("aceite guardou = %v", p.guardou)
	}
}

// Spec 117: com a leitura do histórico oferecida, a busca diz que o que há na pasta sai dela; sem a leitura, não cita o que não existe ali.
func TestLancar_BuscaApontaOHistorico(t *testing.T) {
	historico := equipe.LeituraComum{Ferramenta: ia.Ferramenta{Nome: verHistorico, Nivel: 1}}
	for _, leituras := range [][]equipe.LeituraComum{nil, {historico}} {
		f := iateste.Novo(iateste.Chamadas(chamada("1", BuscarPasta.Nome, `{"termo":"Maria"}`)), iateste.Texto("ok"))
		p := equipe.Pedido{Agora: time.Now(), Leituras: leituras}
		if _, err := New(&portaFalsa{arquivadas: []Pasta{{Nome: "Maria"}}}, f).Lancar(t.Context(), p, Documento{}); err != nil {
			t.Fatal(err)
		}
		ms := f.Pedidos()[1].Mensagens
		if r := ms[len(ms)-1].Resultados[0].Conteudo; strings.Contains(r, "soAPasta") != (len(leituras) > 0) {
			t.Errorf("com %d leituras: %s", len(leituras), r)
		}
	}
}
