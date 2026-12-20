package processos

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// calculosFalso é o serviço de cálculos com respostas fixas; guarda o que recebeu.
type calculosFalso struct {
	mu       sync.Mutex
	calculo  motor.Calculo
	tipos    []motor.TipoDeCalculo
	erro     error
	pedidos  []motor.Pedido
	anexados []dadosAnexar
}

func (f *calculosFalso) Tipos(context.Context) ([]motor.TipoDeCalculo, error) { return f.tipos, f.erro }

func (f *calculosFalso) Calcular(_ context.Context, _ sessao.Identidade, p motor.Pedido) (motor.Calculo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pedidos = append(f.pedidos, p)
	c := f.calculo
	c.AjustesDoCaco = p.AjustesDoCaco
	return c, f.erro
}

func (f *calculosFalso) Obter(context.Context, sessao.Identidade, pgtype.UUID) (motor.Calculo, error) {
	return f.calculo, f.erro
}

func (f *calculosFalso) Listar(context.Context, sessao.Identidade, motor.Filtro) ([]motor.Calculo, error) {
	return []motor.Calculo{f.calculo}, f.erro
}

func (f *calculosFalso) Anexar(_ context.Context, _ sessao.Identidade, id pgtype.UUID, formato string, chave pgtype.UUID) (motor.Anexo, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.anexados = append(f.anexados, dadosAnexar{CalculoID: id, Formato: formato, Chave: chave})
	return motor.Anexo{Nome: "Cálculo previdenciario_atrasados — 0001234-56.2024.4.05.8100 — 20/12/2026.pdf"}, nil
}

const idCalculo = "0190f000-0000-7000-8000-0000000000c1"

func calculoDeExemplo() motor.Calculo {
	var id, proc pgtype.UUID
	_ = id.Scan(idCalculo)
	_ = proc.Scan("0190f000-0000-7000-8000-0000000000a1")
	return motor.Calculo{ID: id, Tipo: "previdenciario_atrasados", ProcessoID: proc, CriadoEm: time.Date(2026, 12, 20, 15, 0, 0, 0, time.UTC),
		Resultado: motor.Resultado{Titulo: "Atrasados do INSS — Maria", DataBase: "2026-11-30",
			Resumo: []motor.Item{{Rotulo: "Total devido", Valor: "52183.47", Tipo: motor.ValorMoeda, Destaque: true},
				{Rotulo: "Prescritas", Valor: "1200.00", Tipo: motor.ValorMoeda}, {Rotulo: "Enquadramento", Valor: "RPV", Tipo: motor.ValorTexto}},
			Criterios: []motor.Criterio{{Rotulo: "Índice", Escolha: "INPC", Padrao: true},
				{Rotulo: "Juros", Escolha: "1% ao mês", Padrao: false, PorForcaDoTitulo: true}},
			Tabelas: []motor.Tabela{{Colunas: []motor.Coluna{{Chave: "mes", Tipo: motor.ValorMes}, {Chave: "devido", Tipo: motor.ValorMoeda}},
				Linhas: []motor.Linha{{Valores: map[string]*string{"mes": motor.Texto("2021-03"), "devido": motor.Texto("1100.00")}}}}},
			Avisos: []string{"Cálculo elaborado com os critérios do quadro 'Critérios adotados'; confira antes de protocolar."}}}
}

var quemCalcula = sessao.Identidade{TenantID: pgtype.UUID{Bytes: [16]byte{1}, Valid: true},
	UsuarioID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true}, Papel: sessao.Atendente}

func chamada(nome, entrada string) ia.Chamada {
	return ia.Chamada{ID: "c1", Nome: nome, Entrada: json.RawMessage(entrada)}
}

// rodarCalculo roda a equipe com o serviço dado, uma chamada e o texto final; devolve a resposta e o resultado da ferramenta.
func rodarCalculo(t *testing.T, s Calculos, quem sessao.Identidade, ch ia.Chamada, final string) (equipe.Resposta, ia.Resultado) {
	t.Helper()
	f := iateste.Novo(iateste.Chamadas(ch), iateste.Texto(final))
	e := NovaEquipe(nil, f).ComCalculos(s)
	resp, err := e.ResponderEquipe(t.Context(), equipe.Pedido{Quem: quem, Agora: time.Now(),
		Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "faz os atrasados"}}})
	if err != nil {
		t.Fatal(err)
	}
	ms := f.Pedidos()[1].Mensagens
	return resp, ms[len(ms)-1].Resultados[0]
}

const entradaFazerOk = `{"tipo":"previdenciario_atrasados","formulario":{"dib":"2019-03-01"},"observacoes":"o título fixou 1% ao mês",
	"ajustesDoCaco":[{"campo":"juros_titulo","para":"1% a.m.","trecho":"o título fixou 1% ao mês"}]}`

func TestCalculos_SemServicoRespondeIndisponivel(t *testing.T) {
	for _, f := range FerramentasDeCalculo {
		_, res := rodarCalculo(t, nil, quemCalcula, chamada(f.Nome, `{}`), "ok")
		if !res.Erro || res.Conteudo != calculosIndisponiveis {
			t.Errorf("%s: %+v", f.Nome, res)
		}
	}
}

func TestFazerCalculo_DevolveOResumoProntoESoOResumo(t *testing.T) {
	s := &calculosFalso{calculo: calculoDeExemplo()}
	resp, res := rodarCalculo(t, s, quemCalcula, chamada(FazerCalculo.Nome, entradaFazerOk), "Total devido: R$ 52.183,47.")
	if res.Erro {
		t.Fatalf("resultado = %+v", res)
	}
	for _, quero := range []string{"R$ 52.183,47", "R$ 1.200,00", "30/11/2026", "Juros: 1% ao mês (por força do título)",
		"/v1/calculos/" + idCalculo + "/arquivo?formato=pdf", "formato=docx", "formato=xlsx", "Entendi assim", "podeAnexar\":true"} {
		if !strings.Contains(res.Conteudo, quero) {
			t.Errorf("sem %q em %s", quero, res.Conteudo)
		}
	}
	if strings.Contains(res.Conteudo, "1100") || strings.Contains(res.Conteudo, "Índice: INPC") {
		t.Errorf("tabela ou critério padrão foram ao modelo: %s", res.Conteudo)
	}
	if len(s.pedidos) != 1 || s.pedidos[0].Origem != "caco" || len(s.pedidos[0].AjustesDoCaco) != 1 || *s.pedidos[0].Observacoes == "" {
		t.Errorf("pedidos = %+v", s.pedidos)
	}
	if resp.Texto != "Total devido: R$ 52.183,47." {
		t.Errorf("texto conferido foi trocado: %q", resp.Texto)
	}
}

// Spec 094, teste (b): número da resposta que não está no resultado troca a resposta pelo resumo pronto.
func TestFazerCalculo_GuardaTrocaNumeroInventado(t *testing.T) {
	s := &calculosFalso{calculo: calculoDeExemplo()}
	resp, _ := rodarCalculo(t, s, quemCalcula, chamada(FazerCalculo.Nome, entradaFazerOk), "Deu R$ 52.200,00, mais ou menos, até 01/12/2026.")
	if strings.Contains(resp.Texto, "52.200") || !strings.Contains(resp.Texto, "R$ 52.183,47") || !strings.Contains(resp.Texto, "formato=xlsx") {
		t.Errorf("resposta = %q", resp.Texto)
	}
}

func TestFazerCalculo_ErrosViramFraseUtil(t *testing.T) {
	casos := []struct {
		erro  error
		quero []string
	}{
		{&motor.ErroDeIndices{Faltando: []motor.Faltando{{Serie: motor.SerieINPC, Meses: []string{"2026-11", "2026-12"}}}},
			[]string{"falta INPC de 11/2026, 12/2026", "Banco Central ainda não publicou", "data da conta em 10/2026", "Não calcule"}},
		{&motor.ErroDeCampo{Campo: "dib", Motivo: "depois da data final"}, []string{"o campo dib depois da data final", "Pergunte"}},
		{motor.ErrTipoDesconhecido, []string{"não está no catálogo"}},
		{motor.ErrNaoEncontrado, []string{"Não achei esse cálculo"}},
		{errors.New("banco caiu"), []string{"nada foi gravado"}},
	}
	for _, c := range casos {
		_, res := rodarCalculo(t, &calculosFalso{erro: c.erro}, quemCalcula, chamada(FazerCalculo.Nome, entradaFazerOk), "ok")
		for _, q := range c.quero {
			if !res.Erro || !strings.Contains(res.Conteudo, q) {
				t.Errorf("%v: sem %q em %+v", c.erro, q, res)
			}
		}
	}
}

// Motor recusou e o modelo inventou o número: a resposta vira a recusa (proibido calcular de cabeça).
func TestFazerCalculo_RecusaSemNumeroDeCabeca(t *testing.T) {
	s := &calculosFalso{erro: &motor.ErroDeIndices{Faltando: []motor.Faltando{{Serie: motor.SerieINPC, Meses: []string{"2026-12"}}}}}
	resp, _ := rodarCalculo(t, s, quemCalcula, chamada(FazerCalculo.Nome, entradaFazerOk), "Estimo uns R$ 50.000,00.")
	if strings.Contains(resp.Texto, "50.000") || !strings.Contains(resp.Texto, "11/2026") {
		t.Errorf("resposta = %q", resp.Texto)
	}
	ok, _ := rodarCalculo(t, s, quemCalcula, chamada(FazerCalculo.Nome, entradaFazerOk), "Falta o INPC de 12/2026; refaço com a conta em 11/2026?")
	if !strings.HasPrefix(ok.Texto, "Falta o INPC") {
		t.Errorf("explicação com os meses da recusa foi trocada: %q", ok.Texto)
	}
}

func TestFazerCalculo_EntradaForaDoEsquemaNaoCalcula(t *testing.T) {
	longa, _ := json.Marshal(strings.Repeat("a", 4001))
	for _, en := range []string{`{"tipo":"criminal_dosimetria","formulario":{}}`, `{"tipo":"previdenciario_atrasados","formulario":[1]}`,
		`{"tipo":"previdenciario_atrasados","formulario":{},"observacoes":` + string(longa) + `}`,
		`{"tipo":"previdenciario_atrasados","formulario":{},"ajustesDoCaco":[{"campo":"x","para":1}]}`} {
		s := &calculosFalso{calculo: calculoDeExemplo()}
		if _, res := rodarCalculo(t, s, quemCalcula, chamada(FazerCalculo.Nome, en), "ok"); !res.Erro || len(s.pedidos) != 0 {
			t.Errorf("%s: %+v, pedidos %d", en, res, len(s.pedidos))
		}
	}
}

func TestCalculos_PapelAbaixoRecusa(t *testing.T) {
	s := &calculosFalso{calculo: calculoDeExemplo()}
	sem := quemCalcula
	sem.Papel = ""
	if _, res := rodarCalculo(t, s, sem, chamada(FazerCalculo.Nome, entradaFazerOk), "ok"); !res.Erro || len(s.pedidos) != 0 {
		t.Errorf("sem papel calculou: %+v", res)
	}
}

func TestVerEListarCalculos(t *testing.T) {
	s := &calculosFalso{calculo: calculoDeExemplo()}
	resp, res := rodarCalculo(t, s, quemCalcula, chamada(VerCalculo.Nome, `{"calculoId":"`+idCalculo+`"}`), "Total devido: R$ 52.183,47; parcela de 03/2021: R$ 1.100,00.")
	if res.Erro || !strings.Contains(res.Conteudo, "respostaPronta") || !strings.Contains(resp.Texto, "R$ 1.100,00") {
		t.Errorf("ver: %+v / %q", res, resp.Texto)
	}
	_, res = rodarCalculo(t, s, quemCalcula, chamada(ListarCalculos.Nome, `{"limite":10}`), "ok")
	if res.Erro || !strings.Contains(res.Conteudo, "Total devido: R$ 52.183,47") || !strings.Contains(res.Conteudo, "20/12/2026") {
		t.Errorf("listar: %+v", res)
	}
	_, res = rodarCalculo(t, s, quemCalcula, chamada(VerCalculo.Nome, `{"calculoId":"x"}`), "ok")
	if !res.Erro {
		t.Errorf("id inválido passou: %+v", res)
	}
	s.tipos = []motor.TipoDeCalculo{{Tipo: "previdenciario_atrasados", Nome: "Atrasados do INSS"}}
	if _, res = rodarCalculo(t, s, quemCalcula, chamada(ListarTiposDeCalculo.Nome, `{}`), "ok"); !strings.Contains(res.Conteudo, "Atrasados do INSS") {
		t.Errorf("tipos: %+v", res)
	}
}

// Spec 094, teste (c): anexar sem a confirmação não chama Anexar; o aceite chama uma vez, com a chave da proposta.
func TestAnexar_SemConfirmacaoNaoAnexa(t *testing.T) {
	s := &calculosFalso{calculo: calculoDeExemplo()}
	resp, res := rodarCalculo(t, s, quemCalcula, chamada(AnexarCalculoAoProcesso.Nome, `{"calculoId":"`+idCalculo+`","formato":"pdf"}`), "Confirma no cartão.")
	if res.Erro || len(s.anexados) != 0 || resp.Acao == nil || resp.Acao.Tipo != AcaoAnexarCalculo || !strings.Contains(resp.Acao.Resumo, "PDF") {
		t.Fatalf("proposta: %+v, acao %+v, anexados %d", res, resp.Acao, len(s.anexados))
	}
	e := NovaEquipe(nil, nil).ComCalculos(s)
	sem := quemCalcula
	sem.Papel = ""
	if _, err := e.ExecutarAcao(t.Context(), sem, *resp.Acao); !errors.Is(err, ErrSemPermissao) || len(s.anexados) != 0 {
		t.Fatalf("sem papel: %v, anexados %d", err, len(s.anexados))
	}
	texto, err := e.ExecutarAcao(t.Context(), quemCalcula, *resp.Acao)
	if err != nil || !strings.Contains(texto, "Anexei") || len(s.anexados) != 1 {
		t.Fatalf("aceite: %q, %v, anexados %d", texto, err, len(s.anexados))
	}
	if a := s.anexados[0]; a.Formato != "pdf" || a.CalculoID.String() != idCalculo || !a.Chave.Valid {
		t.Errorf("anexado = %+v", a)
	}
}

func TestAnexar_SemVinculoNaoPropoe(t *testing.T) {
	c := calculoDeExemplo()
	c.ProcessoID = pgtype.UUID{}
	s := &calculosFalso{calculo: c}
	resp, res := rodarCalculo(t, s, quemCalcula, chamada(AnexarCalculoAoProcesso.Nome, `{"calculoId":"`+idCalculo+`","formato":"xlsx"}`), "ok")
	if !res.Erro || resp.Acao != nil || !strings.Contains(res.Conteudo, "não está ligado") {
		t.Errorf("sem vínculo: %+v, acao %+v", res, resp.Acao)
	}
	if _, res = rodarCalculo(t, s, quemCalcula, chamada(AnexarCalculoAoProcesso.Nome, `{"calculoId":"`+idCalculo+`","formato":"odt"}`), "ok"); !res.Erro {
		t.Errorf("formato fora passou: %+v", res)
	}
}
