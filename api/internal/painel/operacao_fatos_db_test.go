package painel

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Spec 117, critério 4: a tarefa que não é de ninguém aparece para quem não é da direção, na visão dela e em pessoa ninguém; a de colega e
// a de espaço privado, não.
func TestOperacao_SemResponsavelNaoSome(t *testing.T) {
	m := novaMesaOperacao(t)
	ana, beto := m.sessoes["ana"].UsuarioID, m.sessoes["beto"].UsuarioID
	m.tarefaAberta(t, m.a, "Do Beto", beto, nil, nil, "pendente")
	m.tarefaAberta(t, m.a, "Da Ana", ana, nil, nil, "pendente")
	m.tarefaAberta(t, m.a, "De ninguém", nil, nil, nil, "pendente")
	m.tarefaAberta(t, m.a, "De quem saiu", m.inativo, nil, nil, "pendente")
	m.tarefaAberta(t, m.sessoes["outro"].TenantID, "De outro escritório", nil, nil, nil, "pendente")
	privada := m.tarefaAberta(t, m.a, "Segredo", nil, nil, nil, "pendente")
	lista := inserir(t, m.pool, `WITH e AS (INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'Direção', 'zz', true) RETURNING id)
		INSERT INTO listas (tenant_id, espaco_id, nome, ordem) SELECT $1, id, 'Só da direção', 'a' FROM e RETURNING id`, m.a)
	m.mudar(t, `WITH s AS (INSERT INTO status_tarefa (tenant_id, espaco_id, nome, grupo, ordem) SELECT tenant_id, espaco_id, 'Aberta', 'nao_iniciado', 0 FROM listas WHERE id = $2 RETURNING id)
		UPDATE tarefas SET lista_id = $2, status_id = (SELECT id FROM s) WHERE id = $1`, privada, lista)

	nomes := func(is []ItemOperacao) (out []string) {
		for _, it := range is {
			out = append(out, it.Nome)
		}
		slices.Sort(out)
		return out
	}
	sem := []string{"De ninguém", "De quem saiu"}
	minha := m.ver(t, "beto", OperacaoCarteira, "eu", "").parte(t, "tarefas abertas")
	if minha.Total != 1 || minha.SemResponsavel != 2 || !slices.Equal(nomes(minha.SemDono), sem) {
		t.Errorf("carteira do Beto = %+v", minha)
	}
	v := m.ver(t, "beto", OperacaoCarteira, "ninguém", "")
	p := v.parte(t, "tarefas abertas")
	if p.Total != 2 || !slices.Equal(nomes(p.Itens), sem) || strings.Contains(v.Visao, "só a administração") {
		t.Errorf("ninguém = %+v, visão %q", p, v.Visao)
	}
	for _, it := range p.Itens {
		if quer := it.Nome == "De quem saiu"; (len(it.QuemSaiu) == 1) != quer || it.Responsavel != ninguemDefinido || it.Nome == tarefa.TituloOculto {
			t.Errorf("item = %+v", it)
		}
	}
	if n := minha.DeOutros + p.DeOutros; n != 0 {
		t.Errorf("o atendente ficou sabendo de %d tarefas de colega", n)
	}
	if d := m.ver(t, "admin", OperacaoCarteira, "eu", ""); d.parte(t, "tarefas abertas").DeOutros != 2 || d.Vazio != "" {
		t.Errorf("a direção não soube das de outras pessoas: %+v", d)
	}
	if d := m.ver(t, "admin", OperacaoCarteira, "ninguem", "").parte(t, "tarefas abertas"); d.Total != 3 {
		t.Errorf("direção vê também a privada: %+v", d)
	}
}

// Quem cuidava e saiu é dito na pasta ativa e na arquivada: a resposta não pode mandar falar com quem não está mais lá.
func TestOperacao_DizQuemSaiu(t *testing.T) {
	m := novaMesaOperacao(t)
	saiu := m.nomeDe(t, m.inativo)
	m.pasta(t, m.a, "Dalva Prates", m.inativo, nil, true)
	m.pasta(t, m.a, "Olavo Prates", m.inativo, nil, false)
	if v := m.ver(t, "beto", OperacaoCarteira, "", "Dalva Prates"); !strings.Contains(v.PastaArquivada, "advogado "+saiu+" (saiu do escritório)") {
		t.Errorf("arquivada = %q", v.PastaArquivada)
	}
	for assunto, parte := range map[string]string{OperacaoCarteira: "clientes", OperacaoResponsavel: "pastas"} {
		it := m.ver(t, "beto", assunto, "", "Olavo Prates").parte(t, parte).Itens[0]
		if it.Responsavel != ninguemDefinido || !slices.Equal(it.QuemSaiu, []string{saiu}) {
			t.Errorf("%s = %+v", assunto, it)
		}
	}
}

// Duas pastas arquivadas de mesmo nome são dois clientes: o campo diz quantas, para a resposta não juntar os responsáveis numa só.
func TestOperacao_ArquivadasHomonimas(t *testing.T) {
	m := novaMesaOperacao(t)
	m.pasta(t, m.a, "Filó Dias", m.sessoes["ana"].UsuarioID, nil, true)
	m.pasta(t, m.a, "Filó Dias", m.sessoes["beto"].UsuarioID, nil, true)
	if v := m.ver(t, "beto", OperacaoResponsavel, "", "Filó Dias"); !strings.Contains(v.PastaArquivada, "2 pastas arquivadas") || !strings.Contains(v.PastaArquivada, "clientes diferentes") {
		t.Errorf("arquivada = %q", v.PastaArquivada)
	}
}

func (m *mesaOperacao) nomeDe(t *testing.T, id pgtype.UUID) (nome string) {
	t.Helper()
	if err := m.pool.QueryRow(t.Context(), `SELECT nome FROM usuarios WHERE id = $1`, id).Scan(&nome); err != nil {
		t.Fatal(err)
	}
	return nome
}

// O assunto que não acha nada do cliente traz a tarefa que só o cita, também a concluída; do cliente travado, só para a direção.
func TestOperacao_TarefaSoltaQueCita(t *testing.T) {
	m := novaMesaOperacao(t)
	pasta := m.pasta(t, m.a, "Genésio Umbuzeiro Lins", nil, nil, true)
	m.tarefaAberta(t, m.a, "Emitir a guia de Genesio Umbuzeiro Lins", m.sessoes["ana"].UsuarioID, nil, nil, "concluida")
	v := m.ver(t, "beto", OperacaoAguardando, "", "genesio umbuzeiro lins")
	if len(v.TarefasSoltas) != 1 || !slices.Equal(v.TarefasSoltas[0].Responsaveis, []string{"Ana"}) || v.PastaArquivada == "" {
		t.Errorf("solta = %+v, arquivada = %q", v.TarefasSoltas, v.PastaArquivada)
	}
	m.mudar(t, `UPDATE clientes SET processamento_autorizado = false WHERE id = $1`, pasta)
	if v := m.ver(t, "beto", OperacaoAguardando, "", "genesio umbuzeiro lins"); len(v.TarefasSoltas) != 0 {
		t.Errorf("a do travado apareceu: %+v", v.TarefasSoltas)
	}
	if v := m.ver(t, "admin", OperacaoAguardando, "", "genesio umbuzeiro lins"); len(v.TarefasSoltas) != 1 {
		t.Errorf("a direção não viu: %+v", v.TarefasSoltas)
	}
}

// As paradas são só tarefas e dizem quantas pendências há nas pastas; o nome encurtado da parte vale.
func TestOperacao_ParadasApontamAsPendencias(t *testing.T) {
	m := novaMesaOperacao(t)
	m.pendenciaDe(t, m.a, m.pasta(t, m.a, "Olga Reis", m.sessoes["ana"].UsuarioID, nil, false), "outro", "Achar o contrato", 40, false)
	if v := m.ver(t, "beto", OperacaoParadas, "", ""); !strings.Contains(v.ForaDaqui, "1 pendências") || !strings.Contains(v.ForaDaqui, "assunto pendencias") {
		t.Errorf("fora daqui = %q", v.ForaDaqui)
	}
	if v := m.ver(t, "beto", OperacaoParadas, "", "Anacleto Mandacaru"); v.ForaDaqui != "" || v.Respondeu() {
		t.Errorf("termo que não existe: respondeu = %v, fora daqui = %q", v.Respondeu(), v.ForaDaqui)
	}
	v, err := m.op.Ver(t.Context(), m.sessoes["beto"], m.agora, PedidoDaOperacao{Assunto: OperacaoPendencias, Parte: "pendências"})
	if err != nil || v.parte(t, "pendências das pastas").Total != 1 {
		t.Errorf("parte encurtada = %+v (%v)", v, err)
	}
}
