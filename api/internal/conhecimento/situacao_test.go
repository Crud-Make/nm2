package conhecimento

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/plataforma/testebanco"
)

func (b base) gravar(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := b.pool.Exec(t.Context(), sql, args...); err != nil {
		t.Fatalf("%v\n%s", err, sql)
	}
}

func (b base) clienteFicticio(t *testing.T) (id pgtype.UUID) {
	t.Helper()
	if err := b.pool.QueryRow(t.Context(), "INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Cliente Fictício') RETURNING id", b.a.TenantID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (b base) marcar(t *testing.T, id pgtype.UUID, situacao string, valeAte string) {
	t.Helper()
	var d pgtype.Date
	if valeAte != "" {
		if err := d.Scan(valeAte); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.s.MarcarSituacao(t.Context(), b.a, id, situacao, d); err != nil {
		t.Fatal(err)
	}
}

func (b base) situacoes(t *testing.T) map[string]string {
	t.Helper()
	fs, err := b.s.Listar(t.Context(), b.a.TenantID, false, true, nil)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	for _, f := range fs {
		m[f.Nome] = f.Situacao
	}
	return m
}

// Spec 106, itens 2 a 4: a regra automática, a marca que a vence, a data vencida e o que vai em toda área.
func TestSituacao_AutomaticaMarcaEMaterialInstitucional(t *testing.T) {
	b := novaBase(t)
	const texto = "Rotina da equipe, versão "
	nova := func(nome, tipo string) pgtype.UUID {
		t.Helper()
		if tipo == tipoFAQ {
			return b.indexada(t, b.a, nome, tipo, "## P: rotina da equipe\n## R: "+texto+nome)
		}
		return b.indexada(t, b.a, nome, tipo, texto+nome)
	}
	drive := func(id pgtype.UUID, caminho string) {
		t.Helper()
		b.gravar(t, `INSERT INTO drive_arquivos (tenant_id, arquivo_id, modificado_em, fonte_id, nome, mime, caminho)
			VALUES ($1, $2::uuid::text, now(), $2::uuid, 'x', 'text/plain', $3)`, b.a.TenantID, id, caminho)
	}
	faq, prefixo := nova("FAQ", tipoFAQ), nova("CACO-Rotina", tipoDocumento)
	drive(nova("Da pasta", tipoDocumento), "TREINAMENTO CACO/tabela.pdf")
	drive(nova("De outra pasta", tipoDocumento), "Outra/tabela.pdf")
	b.gravar(t, `WITH k AS (INSERT INTO tokens_canal_conhecimento (tenant_id, nome, hash, criado_por) VALUES ($1, 'Claude', sha256(uuidv7()::text::bytea), $3) RETURNING id)
		INSERT INTO bases_canal_conhecimento (tenant_id, chave, fonte_id, hash_conteudo, token_id) SELECT $1, 'base', $2, repeat('a', 64), id FROM k`,
		b.a.TenantID, nova("Do canal", tipoDocumento), b.a.UsuarioID)
	anexo, doCliente := nova("Anexo do chat", tipoDocumento), nova("CACO-do-cliente", tipoDocumento)
	b.gravar(t, "UPDATE fontes_conhecimento SET cliente_id = $2 WHERE id = $1", doCliente, b.clienteFicticio(t))
	tarefas := b.indexada(t, b.a, "CACO-tarefas", tipoDocumento, "# Rotina da equipe\n\n**ID:** 86adx58y4\n\nTexto da tarefa.")

	conferir := func(onde string, quer map[string]string, emTodaArea ...string) {
		t.Helper()
		for nome, s := range b.situacoes(t) {
			if s != quer[nome] {
				t.Errorf("%s: %s = %s, quero %s", onde, nome, s, quer[nome])
			}
		}
		r, err := b.s.BuscarInstitucional(t.Context(), b.a.TenantID, "rotina da equipe", 10)
		var fontes []string
		for _, i := range r.Itens {
			fontes = append(fontes, i.Fonte)
		}
		slices.Sort(fontes)
		if err != nil || !slices.Equal(fontes, emTodaArea) {
			t.Errorf("%s: em toda área = %q (%v), quero %q", onde, fontes, err, emTodaArea)
		}
	}
	quer := map[string]string{"FAQ": "oficial", "CACO-Rotina": "oficial", "Da pasta": "oficial", "Do canal": "oficial",
		"De outra pasta": "nao_validada", "Anexo do chat": "nao_validada", "CACO-do-cliente": "nao_validada", "CACO-tarefas": "nao_validada"}
	conferir("automática", quer, "CACO-Rotina", "Da pasta", "Do canal", "FAQ")

	hoje := time.Now().In(fusoSP)
	embedadas := b.falso.chamadas.Load()
	b.marcar(t, faq, "nao_validada", "")
	b.marcar(t, prefixo, "oficial", hoje.AddDate(0, 0, -1).Format(formatoData))
	b.marcar(t, anexo, "oficial", hoje.Format(formatoData))
	b.marcar(t, doCliente, "oficial", "")
	b.marcar(t, tarefas, "oficial", "")
	if n := b.falso.chamadas.Load(); n != embedadas {
		t.Errorf("mudar a situação embedou de novo: %d chamadas", n-embedadas)
	}
	quer["FAQ"], quer["CACO-Rotina"], quer["Anexo do chat"], quer["CACO-do-cliente"], quer["CACO-tarefas"] = "nao_validada", "historica", "oficial", "oficial", "oficial"
	conferir("marcada", quer, "Anexo do chat", "CACO-Rotina", "Da pasta", "Do canal") // a vencida segue, como histórica

	b.marcar(t, faq, situacaoAutomatica, "")
	quer["FAQ"] = "oficial"
	conferir("de volta à automática", quer, "Anexo do chat", "CACO-Rotina", "Da pasta", "Do canal", "FAQ")
}

// Item 3: o dia é o de São Paulo. Nas duas pontas do mundo a data da conexão difere da daqui a qualquer hora.
func TestSituacao_DataNoFusoDeSaoPaulo(t *testing.T) {
	b := novaBase(t)
	id := b.indexada(t, b.a, "Tabela", tipoDocumento, "Honorários.")
	hoje := time.Now().In(fusoSP)
	for _, fuso := range []string{"Pacific/Kiritimati", "Etc/GMT+12"} {
		for dias, quer := range map[int]string{0: "oficial", -1: "historica"} {
			b.marcar(t, id, "oficial", hoje.AddDate(0, 0, dias).Format(formatoData))
			tx, err := b.pool.Begin(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			var got string
			_, err = tx.Exec(t.Context(), "SELECT set_config('timezone', $1, true)", fuso)
			if err == nil {
				err = tx.QueryRow(t.Context(), "SELECT situacao FROM situacoes_fontes WHERE fonte_id = $1", id).Scan(&got)
			}
			_ = tx.Rollback(t.Context())
			if err != nil || got != quer {
				t.Errorf("%s, hoje%+d: %s (%v), quero %s", fuso, dias, got, err, quer)
			}
		}
	}
}

// Item 5: o trecho chega com a situação da fonte; o mesmo texto em duas fontes cita a oficial; o atendimento segue igual.
func TestBuscar_TrechoTrazASituacao(t *testing.T) {
	b := novaBase(t)
	velha := b.indexada(t, b.a, "Tabela velha", tipoDocumento, "Honorários: R$ 100,00.")
	b.indexada(t, b.a, "Anexo", tipoDocumento, "Honorários: R$ 200,00.")
	b.indexada(t, b.a, "CACO-Tabela", tipoDocumento, "Honorários: R$ 200,00.")
	b.indexada(t, b.a, "Outra cópia", tipoDocumento, "Honorários: R$ 200,00.")
	b.marcar(t, velha, "historica", "2026-03-10")
	quer := map[string]string{"Tabela velha": "histórica, valeu até 10/03/2026", "CACO-Tabela": "oficial"}
	for nome, buscar := range map[string]func() (Resultado, error){
		"voz": func() (Resultado, error) {
			return b.s.BuscarDoCliente(t.Context(), b.a.TenantID, pgtype.UUID{}, "", "honorários", 8, true)
		},
		"chat": func() (Resultado, error) {
			return b.s.BuscarComDocumentos(t.Context(), b.a.TenantID, pgtype.UUID{}, "honorários", 8)
		},
	} {
		r, err := buscar()
		got := map[string]string{}
		for _, i := range r.Itens {
			got[i.Fonte] = i.Situacao
		}
		if err != nil || len(got) != 2 || got["Tabela velha"] != quer["Tabela velha"] || got["CACO-Tabela"] != quer["CACO-Tabela"] {
			t.Errorf("%s: %v (%v), quero %v", nome, got, err, quer)
		}
	}
}

// Itens 3 e 8: só admin muda, só no próprio escritório, e a mudança fica registrada com quem, de que e para quê.
func TestEditar_SituacaoSoAdminERegistrada(t *testing.T) {
	b := novaBase(t)
	id := b.indexada(t, b.a, "Tabela", tipoDocumento, "Honorários.")
	gestor := b.a
	gestor.Papel = sessao.Gestor
	h := servidor.New(nil, "teste", b.s.Rotas(sessoesFalsas{"adm": b.a, "gestor": gestor, "outro": b.b})...)
	pedir := func(quem, corpo string) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPatch, "/v1/conhecimento/fontes/"+id.String(), strings.NewReader(corpo))
		r.Header.Set("Content-Type", "application/json")
		if quem != "" {
			r.Header.Set("Cookie", sessao.NomeCookie+"="+quem)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	const oficial = `{"situacao":"oficial","valeAte":"2099-12-31"}`
	for _, c := range []struct {
		quem, corpo string
		status      int
	}{
		{"", oficial, 401}, {"gestor", oficial, 403}, {"outro", oficial, 404},
		{"adm", `{"situacao":"vigente"}`, 400}, {"adm", `{"valeAte":"2099-12-31"}`, 400},
		{"adm", `{"situacao":"nao_validada","valeAte":"2099-12-31"}`, 422}, {"adm", `{"situacao":"automatica","valeAte":"2099-12-31"}`, 422},
		{"adm", `{"situacao":"historica","valeAte":"2099-12-31"}`, 422}, {"adm", `{"situacao":"oficial","valeAte":"31/12/2099"}`, 422},
	} {
		if w := pedir(c.quem, c.corpo); w.Code != c.status {
			t.Errorf("%q %s = %d %s, quero %d", c.quem, c.corpo, w.Code, w.Body, c.status)
		}
	}
	if n := testebanco.Eventos(t, b.pool, b.a.TenantID, EventoSituacao); n != 0 || b.situacoes(t)["Tabela"] != "nao_validada" {
		t.Fatalf("recusada mudou a fonte: %d eventos, %v", n, b.situacoes(t))
	}
	w := pedir("adm", oficial)
	var f Fonte
	if err := json.Unmarshal(w.Body.Bytes(), &f); err != nil || w.Code != 200 || f.Situacao != "oficial" || f.SituacaoMarcada != "oficial" || f.ValeAte != "2099-12-31" || f.Estado != estadoPronta {
		t.Fatalf("marcar = %d %s (%v)", w.Code, w.Body, err)
	}
	if w := pedir("adm", `{"situacao":"automatica"}`); w.Code != 200 || strings.Contains(w.Body.String(), "situacaoMarcada") {
		t.Fatalf("voltar à automática = %d %s", w.Code, w.Body)
	}
	conferirRegistro(t, b, id)
}

func conferirRegistro(t *testing.T, b base, id pgtype.UUID) {
	t.Helper()
	var registros []string
	if err := b.pool.QueryRow(t.Context(), `SELECT array_agg(concat_ws(' ', dados->>'de', dados->>'valiaAte', '>', dados->>'para', dados->>'valeAte') ORDER BY id)
		FROM eventos WHERE tenant_id = $1 AND nome = $2 AND dados->>'usuarioId' = $3 AND dados->>'fonteId' = $4`,
		b.a.TenantID, EventoSituacao, b.a.UsuarioID.String(), id.String()).Scan(&registros); err != nil ||
		!slices.Equal(registros, []string{"automatica > oficial 2099-12-31", "oficial 2099-12-31 > automatica"}) {
		t.Errorf("registros = %q (%v)", registros, err)
	}
	var por pgtype.UUID
	if err := b.pool.QueryRow(t.Context(), "SELECT situacao_por FROM fontes_conhecimento WHERE id = $1 AND situacao_em IS NOT NULL", id).Scan(&por); err != nil || por != b.a.UsuarioID {
		t.Errorf("situacao_por = %v (%v)", por, err)
	}
}
