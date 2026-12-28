package historico

import (
	"bytes"
	"strings"
	"testing"
)

func TestLoteIntegro(t *testing.T) {
	dados := arquivoSintetico()
	l := lerLote(dados, esperadoDe(dados), chaveHMACDeTeste(t))
	r := l.relatorio
	if len(r.Problemas) != 0 {
		t.Fatalf("problemas: %+v", r.Problemas)
	}
	if r.Linhas != 6 || r.IDsDistintos != 5 || r.RepetidosIdenticos != 1 || len(l.registros) != 5 {
		t.Fatalf("linhas %d ids %d rep %d regs %d", r.Linhas, r.IDsDistintos, r.RepetidosIdenticos, len(l.registros))
	}
	conferirInventario(t, r)
	reg := map[string]registro{}
	for _, x := range l.registros {
		reg[x.idExterno] = x
	}
	conferirLacunasLote(t, reg)
	if reg["t1"].hmacOriginal != hmacHex(l.chaveHMAC, dividirLinhas(dados)[0]) {
		t.Error("hmac_linha_original tem de ser dos bytes crus, com a chave")
	}
}

func conferirInventario(t *testing.T, r Relatorio) {
	t.Helper()
	if len(r.Chaves) != 15 || r.Chaves[4].Nome != "lista" {
		t.Fatalf("inventário: %+v", r.Chaves)
	}
	pasta := r.Chaves[3]
	if pasta.Presentes != 4 || r.Chaves[14].Nulos != 1 || r.Chaves[14].Tipos["lista"] != 4 {
		t.Errorf("pasta %+v resp %+v", pasta, r.Chaves[14])
	}
	// início: 5 válidos; prazo: t1, t4, t5 "não retornado", t3 data inválida (texto), t2 nulo.
	if r.Datas.Lidas != 5 || r.Datas.EmTexto != 4 {
		t.Errorf("datas %+v", r.Datas)
	}
}

func conferirLacunasLote(t *testing.T, reg map[string]registro) {
	t.Helper()
	if reg["t1"].responsaveis == nil || len(reg["t2"].responsaveis) != 0 || reg["t2"].responsaveis == nil || reg["t3"].responsaveis != nil {
		t.Error("lista vazia e nulo precisam continuar distintos")
	}
	if *reg["t3"].titulo != naoRetornado || reg["t1"].prazoEm != nil || *reg["t1"].prazoTexto != naoRetornado {
		t.Error("'não retornado pela origem.' tem de voltar como veio")
	}
	if *reg["t2"].arquivada != "sim" || reg["t1"].arquivada != nil {
		t.Error("arquivada_historico é texto ou nulo")
	}
	conferirAusenteEPrazo(t, reg)
}

func conferirAusenteEPrazo(t *testing.T, reg map[string]registro) {
	t.Helper()
	if len(reg["t5"].ausentes) != 1 || reg["t5"].ausentes[0] != "pasta" || reg["t5"].pasta != nil {
		t.Errorf("ausente: %v", reg["t5"].ausentes)
	}
	if reg["t2"].prazoEm != nil || *reg["t3"].prazoTexto == "" || reg["t3"].prazoEm != nil {
		t.Error("prazo nulo e prazo inválido não viram data")
	}
}

func TestLoteRejeita(t *testing.T) {
	bom := linhaSintetica("a", nil)
	casos := map[string]struct {
		arquivo string
		campo   string
	}{
		"não JSON":        {bom + "\n{quebrado\n", ""},
		"linha vazia":     {bom + "\n\n" + linhaSintetica("b", nil), ""},
		"sem id":          {linhaSintetica("", nil), "clickup_id"},
		"id ausente":      {linhaSintetica("x", map[string]any{"clickup_id": "<apagar>"}), "clickup_id"},
		"chave estranha":  {linhaSintetica("x", map[string]any{"extra": "1"}), "extra"},
		"arquivada bool":  {linhaSintetica("x", map[string]any{"arquivada_historico": true}), "arquivada_historico"},
		"resp com número": {linhaSintetica("x", map[string]any{"responsaveis_historicos": []any{1}}), "responsaveis_historicos"},
		"resp texto":      {linhaSintetica("x", map[string]any{"responsaveis_historicos": "A"}), "responsaveis_historicos"},
		"repetido difere": {bom + "\n" + linhaSintetica("a", map[string]any{"titulo": "outro"}), "clickup_id"},
		"array na linha":  {"[1,2]", ""},
		"utf8 inválido":   {"{\"clickup_id\":\"\xff\"}", ""},
		"sobra no fim":    {bom + " {}", ""},
	}
	for nome, c := range casos {
		dados := []byte(c.arquivo)
		r := lerLote(dados, esperadoDe(dados), chaveHMACDeTeste(t)).relatorio
		if len(r.Problemas) == 0 || r.Problemas[0].Campo != c.campo {
			t.Errorf("%s: problemas %+v", nome, r.Problemas)
		}
	}
}

func TestLoteConfereHashes(t *testing.T) {
	dados := arquivoSintetico()
	e := esperadoDe(dados)
	for nome, mudar := range map[string]func(*Esperado){
		"md5": func(e *Esperado) { e.MD5 = strings.Repeat("0", 32) },
		"sha": func(e *Esperado) { e.SHA256 = strings.Repeat("0", 64) },
		"tam": func(e *Esperado) { e.Tamanho++ },
	} {
		x := e
		mudar(&x)
		if r := lerLote(dados, x, chaveHMACDeTeste(t)).relatorio; len(r.Problemas) != 1 {
			t.Errorf("%s: %+v", nome, r.Problemas)
		}
	}
}

func TestSanitizacaoNaoVaza(t *testing.T) {
	dados := arquivoSintetico()
	l := lerLote(dados, esperadoDe(dados), chaveHMACDeTeste(t))
	for _, r := range l.registros {
		for _, proibido := range []string{senhaFalsa, chaveFalsa} {
			if bytes.Contains(r.dados, []byte(proibido)) || bytes.Contains(r.metadados, []byte(proibido)) ||
				(r.titulo != nil && strings.Contains(*r.titulo, proibido)) {
				t.Fatalf("credencial em %s", r.idExterno)
			}
		}
		if r.hashLinha != sha256Hex(r.dados) {
			t.Error("hash_linha tem de ser da cópia sanitizada")
		}
	}
	campos := map[string]bool{}
	for _, s := range l.relatorio.Sanitizados {
		campos[s.Campo] = true
		if s.Linha != 4 {
			t.Errorf("linha sanitizada %d", s.Linha)
		}
	}
	for _, c := range []string{"titulo", "metadados_parciais.api", "metadados_parciais.lista[1]"} {
		if !campos[c] {
			t.Errorf("faltou caminho %s em %v", c, campos)
		}
	}
}

func TestSanitizacaoPadroes(t *testing.T) {
	for _, s := range []string{
		"Authorization: Bearer abcdefghijklmnop1234",
		"jwt " + "eyJ" + "hbGciOiJIUzI1NiJ9." + "eyJ" + "zdWIiOiIxMjM0In0.c2lnbmF0dXJhZmFsc2E",
		"chave " + "AK" + "IAABCDEFGHIJKLMNOP", "ghp_" + strings.Repeat("a1", 18),
		"https://usuario:" + senhaFalsa + "@exemplo.com/x", "https://x.com/?key=" + senhaFalsa,
		"senha=" + senhaFalsa, chaveFalsa,
	} {
		limpo, _ := mascarar(s)
		if limpo == s || !strings.Contains(limpo, removida) {
			t.Errorf("não mascarou: %q -> %q", s, limpo)
		}
	}
	limpo, rev := mascarar("valor Zq8Kx2Lm9Pw4Rt7Yb3Nc6Vd1Hf5Jg0Qs")
	if !rev || strings.Contains(limpo, "Zq8Kx2") {
		t.Errorf("entropia: %q %v", limpo, rev)
	}
	for _, ok := range []string{"Tarefa comum do escritório", "https://app.clickup.com/t/86a1b2c3d", "senha incorreta",
		"Processo 0001234-56.2026.8.26.0100"} {
		if l, rev := mascarar(ok); l != ok || rev {
			t.Errorf("mexeu em texto comum: %q -> %q", ok, l)
		}
	}
}
