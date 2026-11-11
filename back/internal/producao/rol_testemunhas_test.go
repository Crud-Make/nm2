package producao

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/audiencia"
)

// audienciaComRol cria, no escritório do token, cliente, processo com vara e audiência com duas testemunhas.
func (e escritorios) audienciaComRol(t *testing.T, token string) (audienciaID, clienteID pgtype.UUID) {
	t.Helper()
	quem := e.usuario(t, token, "Dra. Laura", "atendente")
	clienteID = e.inserir(t, `INSERT INTO clientes (tenant_id, nome) VALUES ($1, 'Maria Souza') RETURNING id`, e.tenant[token])
	proc := e.inserir(t, `INSERT INTO processos (tenant_id, numero_cnj, vara) VALUES ($1, '00012345520268260100', '2ª Vara Cível') RETURNING id`, e.tenant[token])
	audienciaID = e.inserir(t, `INSERT INTO audiencias (tenant_id, cliente_id, processo_id, tipo, data_hora, criado_por)
		VALUES ($1, $2, $3, 'instrucao_julgamento', now() + interval '7 days', $4) RETURNING id`, e.tenant[token], clienteID, proc, quem)
	e.inserir(t, `INSERT INTO testemunhas_audiencia (tenant_id, audiencia_id, nome, cpf, endereco, criado_por)
		VALUES ($1, $2, 'Ana Lima', '111.222.333-44', 'Rua A, 10', $3) RETURNING id`, e.tenant[token], audienciaID, quem)
	e.inserir(t, `INSERT INTO testemunhas_audiencia (tenant_id, audiencia_id, nome, criado_por)
		VALUES ($1, $2, 'Bruno Reis', $3) RETURNING id`, e.tenant[token], audienciaID, quem)
	return audienciaID, clienteID
}

// Spec 033, cenário 27: o rol sai com vara e testemunhas da audiência, o documento fica ligado a ela e a aba
// Documentos lista só os dela.
func TestProducao_RolDeTestemunhasDaAudiencia(t *testing.T) {
	e := novosEscritorios(t)
	aud, cliente := e.audienciaComRol(t, "a")
	modelo := e.modelo(t, "a", "Rol de Testemunhas", "{{processo_vara}}\n{{cliente_nome}}\n{{testemunhas_lista}}")
	corpo := `{"modeloId":"` + modelo + `","clienteId":"` + cliente.String() + `","audienciaId":"` + aud.String() + `"}`
	st, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", corpo)
	quero := "2ª Vara Cível\nMaria Souza\n1. Ana Lima — CPF 111.222.333-44, Rua A, 10\n2. Bruno Reis"
	if st != http.StatusCreated || d["conteudo"] != quero || d["audienciaId"] != aud.String() || d["marcadoresFaltando"] != float64(0) {
		t.Fatalf("gerar rol = %d %v", st, d)
	}
	e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+modelo+`"}`)
	_, lista := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao?audienciaId="+aud.String(), "")
	itens := lista["itens"].([]any)
	if len(itens) != 1 || itens[0].(map[string]any)["id"] != d["id"] || itens[0].(map[string]any)["audienciaId"] != aud.String() {
		t.Errorf("lista da audiência = %v", itens)
	}
	if st, _ := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao?audienciaId=x", ""); st != http.StatusBadRequest {
		t.Errorf("audienciaId inválido = %d, quero 400", st)
	}
}

// Isolamento: B não gera com a audiência do A e não lista os documentos dela.
func TestProducao_AudienciaDeOutroTenant404(t *testing.T) {
	e := novosEscritorios(t)
	aud, _ := e.audienciaComRol(t, "a")
	modeloA := e.modelo(t, "a", "Rol de Testemunhas", "{{testemunhas_lista}}")
	e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+modeloA+`","audienciaId":"`+aud.String()+`"}`)
	modeloB := e.modelo(t, "b", "Rol de Testemunhas", "{{testemunhas_lista}}")
	st, p := e.pedir(t, "b", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+modeloB+`","audienciaId":"`+aud.String()+`"}`)
	if st != http.StatusNotFound || p["title"] != "Audiência não encontrada" {
		t.Errorf("B gerar com audiência do A = %d %v, quero 404", st, p)
	}
	if _, l := e.pedir(t, "b", http.MethodGet, "/v1/documentos-producao?audienciaId="+aud.String(), ""); len(l["itens"].([]any)) != 0 {
		t.Errorf("B listou documentos da audiência do A: %v", l)
	}
}

func TestListaDeTestemunhas(t *testing.T) {
	ts := []audiencia.Testemunha{{Nome: "Ana", Cpf: "1"}, {Nome: "Bia", Endereco: "Rua B"}, {Nome: "Caio"}}
	if got := ListaDeTestemunhas(ts); got != "1. Ana — CPF 1\n2. Bia — Rua B\n3. Caio" {
		t.Errorf("lista = %q", got)
	}
	if ListaDeTestemunhas(nil) != "" {
		t.Error("sem testemunha deve ser vazio")
	}
}
