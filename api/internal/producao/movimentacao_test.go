package producao

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 034-D (cenários 25 a 27): movimentação de origem conferida no tenant e qualificação só com o interruptor.

func (e escritorios) movimentacao(t *testing.T, token string, processoID pgtype.UUID) pgtype.UUID {
	t.Helper()
	return e.inserir(t, `INSERT INTO movimentacoes (tenant_id, processo_id, origem, email_id_externo, remetente, assunto,
		recebido_em, data_movimento, texto) VALUES ($1, $2, 'email', uuidv7()::text, 'x@y', 'a', now(), current_date, 't')
		RETURNING id`, e.tenant[token], processoID)
}

func (e escritorios) processo(t *testing.T, token, cnj string) pgtype.UUID {
	t.Helper()
	return e.inserir(t, `INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, $2) RETURNING id`, e.tenant[token], cnj)
}

func TestProducao_MovimentacaoGravaEDevolve(t *testing.T) {
	e := novosEscritorios(t)
	proc := e.processo(t, "a", "00012345520268260100")
	mov := e.movimentacao(t, "a", proc).String()
	corpo := `{"modeloId":"` + e.modelo(t, "a", "M", "x") + `","processoId":"` + proc.String() + `","movimentacaoId":"` + mov + `"}`
	chave := "0190a000-0000-7000-8000-0000000000bb"
	st, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", corpo, "Idempotency-Key", chave)
	if st != http.StatusCreated || d["movimentacaoId"] != mov {
		t.Fatalf("gerar com movimentação = %d %v", st, d)
	}
	if _, de_novo := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", corpo, "Idempotency-Key", chave); de_novo["id"] != d["id"] || de_novo["movimentacaoId"] != mov {
		t.Errorf("repetir a chave = %v", de_novo)
	}
	if _, v := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao/"+d["id"].(string), ""); v["movimentacaoId"] != mov {
		t.Errorf("ver = %v", v)
	}
	_, l := e.pedir(t, "a", http.MethodGet, "/v1/documentos-producao", "")
	if item := l["itens"].([]any)[0].(map[string]any); item["movimentacaoId"] != mov {
		t.Errorf("listar = %v", item)
	}
	_, sem := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+e.modelo(t, "a", "N", "x")+`"}`)
	if _, tem := sem["movimentacaoId"]; tem {
		t.Errorf("sem movimentação devolveu o campo: %v", sem)
	}
}

func TestProducao_MovimentacaoDeOutroTenantOuProcesso404(t *testing.T) {
	e := novosEscritorios(t)
	modelo := e.modelo(t, "a", "M", "x")
	procA, outroA := e.processo(t, "a", "00012345520268260100"), e.processo(t, "a", "00012345520268260200")
	movB := e.movimentacao(t, "b", e.processo(t, "b", "00012345520268260100"))
	movOutro := e.movimentacao(t, "a", outroA)
	for _, corpo := range []string{
		`{"modeloId":"` + modelo + `","movimentacaoId":"` + movB.String() + `"}`,
		`{"modeloId":"` + modelo + `","movimentacaoId":"0190a000-0000-7000-8000-0000000000cc"}`,
		`{"modeloId":"` + modelo + `","processoId":"` + procA.String() + `","movimentacaoId":"` + movOutro.String() + `"}`,
	} {
		st, p := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", corpo)
		if st != http.StatusNotFound || p["title"] != "Movimentação não encontrada" {
			t.Errorf("%s = %d %v, quero 404 da movimentação", corpo, st, p)
		}
	}
	if st, _ := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", `{"modeloId":"`+modelo+`","movimentacaoId":"x"}`); st != http.StatusBadRequest {
		t.Errorf("id inválido = %d, quero 400", st)
	}
}

func TestProducao_PreencherQualificacao(t *testing.T) {
	e := novosEscritorios(t)
	cliente := e.inserir(t, `INSERT INTO clientes (tenant_id, nome, cpf_cnpj, rg, endereco, cep, estado_civil, profissao)
		VALUES ($1, 'Maria', '123', 'RG1', 'Rua A', '01000', 'casada', 'lavradora') RETURNING id`, e.tenant["a"])
	modelo := e.modelo(t, "a", "Q", "{{cliente_nome}}|{{cliente_cpf_cnpj}}|{{cliente_rg}}|{{cliente_endereco}}|{{cliente_cep}}|{{cliente_estado_civil}}|{{cliente_profissao}}")
	base := `{"modeloId":"` + modelo + `","clienteId":"` + cliente.String() + `"`
	cheio := "Maria|123|RG1|Rua A|01000|casada|lavradora"
	casos := map[string]string{
		base + `}`:                               cheio,
		base + `,"preencherQualificacao":true}`:  cheio,
		base + `,"preencherQualificacao":false}`: "Maria|[cliente_cpf_cnpj]|[cliente_rg]|[cliente_endereco]|[cliente_cep]|[cliente_estado_civil]|[cliente_profissao]",
	}
	for corpo, quero := range casos {
		st, d := e.pedir(t, "a", http.MethodPost, "/v1/documentos-producao", corpo)
		if st != http.StatusCreated || d["conteudo"] != quero {
			t.Errorf("%s = %d %v, quero %q", corpo, st, d["conteudo"], quero)
		}
	}
}
