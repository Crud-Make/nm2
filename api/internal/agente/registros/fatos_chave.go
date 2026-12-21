package registros

import (
	"log/slog"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// chaveFatos liga o caminho novo da decisão 036 (fatos pelo código): "" ou "desligado" desliga, "todos" liga para
// todo escritório, "tenants:<uuid>,<uuid>" só para esses. Lida a cada pedido, para desligar sem reiniciar.
const chaveFatos = "NM_CACO_FATOS"

// fatosLigado diz se o tenant vai pelo caminho novo. Valor ilegível desliga (falha fechada no caminho de hoje) e vai
// para o log só como "invalido", sem o valor.
func fatosLigado(tenant pgtype.UUID) bool {
	if !tenant.Valid { // sem tenant não há escritório a ligar, nem com "todos"
		return false
	}
	v := strings.TrimSpace(os.Getenv(chaveFatos))
	switch v {
	case "", "desligado":
		return false
	case "todos":
		return true
	}
	lista, ok := strings.CutPrefix(v, "tenants:")
	if !ok {
		slog.Warn("agente_interno.registros.fatos", "chave", chaveFatos, "resultado", "invalido")
		return false
	}
	ligado := false
	for s := range strings.SplitSeq(lista, ",") {
		var u pgtype.UUID
		if u.Scan(strings.TrimSpace(s)) != nil || !u.Valid {
			slog.Warn("agente_interno.registros.fatos", "chave", chaveFatos, "resultado", "invalido")
			return false
		}
		ligado = ligado || u.Bytes == tenant.Bytes
	}
	return ligado
}
