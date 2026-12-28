package historico

import (
	"crypto/rand"
	"errors"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// chaveHMACDeTeste gera a HISTORICO_HMAC_CHAVE do teste em tempo de execução (nada de chave em arquivo).
func chaveHMACDeTeste(t *testing.T) []byte {
	t.Helper()
	chave := make([]byte, MinChaveHMAC)
	_, _ = rand.Read(chave)
	return chave
}

// Sem a chave, o hash da linha não se recalcula: o HMAC muda com a chave e nunca é o sha256 cru (força bruta de um
// PIN mascarado exige a chave).
func TestHMACLinhaOriginalDependeDaChave(t *testing.T) {
	linha := []byte(`{"clickup_id":"t1","descricao":"PIN 4821"}`)
	a, b := chaveHMACDeTeste(t), chaveHMACDeTeste(t)
	ha, hb := hmacHex(a, linha), hmacHex(b, linha)
	if ha == hb {
		t.Fatal("o HMAC não mudou com a chave")
	}
	if ha == sha256Hex(linha) || hb == sha256Hex(linha) {
		t.Fatal("o HMAC é igual ao sha256 cru da linha")
	}
	if ha != hmacHex(a, linha) || len(ha) != 64 {
		t.Fatalf("HMAC instável ou fora do formato: %q", ha)
	}
	dados := arquivoSintetico()
	for _, r := range lerLote(dados, esperadoDe(dados), a).registros {
		if r.hmacOriginal == sha256Hex(dividirLinhas(dados)[r.linha-1]) {
			t.Fatalf("%s gravaria o sha256 cru", r.idExterno)
		}
	}
}

func TestUsarChaveHMACRecusaCurta(t *testing.T) {
	m := &Modulo{}
	if err := m.UsarChaveHMAC(make([]byte, MinChaveHMAC-1)); err == nil {
		t.Fatal("chave curta aceita")
	}
	chave := chaveHMACDeTeste(t)
	if err := m.UsarChaveHMAC(chave); err != nil {
		t.Fatal(err)
	}
	chave[0] ^= 0xff // a cópia guardada não muda com o slice de quem chamou
	if m.hmac[0] == chave[0] {
		t.Fatal("UsarChaveHMAC não copiou a chave")
	}
}

// Carga sem a chave falha fechado antes de qualquer leitura do banco (o pool nil provaria o contrário com pânico).
func TestCarregarSemChaveHMACFalhaFechado(t *testing.T) {
	m := &Modulo{}
	dados := arquivoSintetico()
	if _, _, err := m.Carregar(t.Context(), sessao.Identidade{Papel: sessao.Admin}, envio(dados)); !errors.Is(err, ErrSemChaveHMAC) {
		t.Fatalf("carga sem chave: %v", err)
	}
}

// No banco: sem a chave nada grava; com ela, cada linha leva o HMAC da linha crua e a versão 1 da chave.
func TestCarregarGravaHMACNoBanco(t *testing.T) {
	bc := novaBaseCarga(t)
	dados := arquivoSintetico()
	sem := New(bc.pool, cifraDeTeste(t), t.TempDir(), Fontes{}, nil, nil)
	if _, _, err := sem.Carregar(t.Context(), bc.a, envio(dados)); !errors.Is(err, ErrSemChaveHMAC) {
		t.Fatalf("carga sem chave: %v", err)
	}
	var fotos int
	if err := bc.pool.QueryRow(t.Context(), `SELECT count(*) FROM fotografias_historicas WHERE tenant_id = $1`,
		bc.a.TenantID).Scan(&fotos); err != nil || fotos != 0 {
		t.Fatalf("carga sem chave gravou %d fotografias (%v)", fotos, err)
	}
	r, _, err := bc.m.Carregar(t.Context(), bc.a, envio(dados))
	if err != nil {
		t.Fatal(err)
	}
	var hmacGravado string
	var versao int16
	if err := bc.pool.QueryRow(t.Context(), `SELECT hmac_linha_original, chave_hmac_versao FROM registros_historicos_clickup
		WHERE fotografia_id = $1 AND id_externo = 't1'`, r.Fotografia.ID).Scan(&hmacGravado, &versao); err != nil {
		t.Fatal(err)
	}
	crua := dividirLinhas(dados)[0]
	if hmacGravado != hmacHex(bc.m.hmac, crua) || hmacGravado == sha256Hex(crua) || versao != versaoChaveHMAC {
		t.Fatalf("gravou %q versão %d", hmacGravado, versao)
	}
}
