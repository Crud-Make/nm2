package conhecimento

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// senhaAnotada acha "senha: valor" (e password, pwd, login/senha, "senha do PJe = valor"): só o valor depois do ":" ou
// "=" vira [protegida], até o espaço ou o fim da linha. Sem ":"/"=" não mexe, para "senha incorreta" ficar intacta.
var senhaAnotada = regexp.MustCompile(`(?i)(\b(?:senha|password|passwd|pwd)\b[^\n:=]{0,30}?[ \t]*[:=][ \t]*)[^\s]+`)

const protegida = "[protegida]"

// mascararSenhas troca o valor de cada senha anotada no texto por [protegida]; é idempotente.
func mascararSenhas(texto string) string {
	return senhaAnotada.ReplaceAllString(texto, "${1}"+protegida)
}

// credencial é o mesmo padrão da sanitização do acervo (agente/acervo, semCredencial): "senha: valor", "token=valor",
// "chave do PJe - valor" e afins. Copiado, não importado: o conhecimento não depende do agente (spec 091, item 8).
var credencial = regexp.MustCompile(`(?i)\b(senha|password|pass|token|chave|login\s*/\s*senha|pin)(\s*(?:do|da|de)?\s*[\wÀ-ú.]{0,20})?\s*[:=–-]\s*\S+`)

// senhaGov pega as anotações do escritório sem ":" depois de "senha": "gov.br: <cpf> / <senha>" (o CPF fica, o acervo
// busca por ele) e "senha gov <valor>". O "[" de fora deixa a máscara idempotente.
var senhaGov = regexp.MustCompile(`(?i)(\bgov\.?br\s*[:=–-]\s*[^\s/]+\s*/\s*|\bsenha\s+(?:d[oa]\s+)?gov(?:\.br)?\s+)[^\s\[]\S*`)

// CredencialRemovida é o marcador que fica no lugar do valor; a auditoria conta o que ainda não foi trocado.
const CredencialRemovida = "[CREDENCIAL_REMOVIDA]" //nolint:gosec // marcador que substitui o valor, não é credencial

// mascararCredenciais troca o valor de senhas e credenciais antes de gravar e de embedar; é idempotente. A fonte
// original (texto ou arquivo) não muda. O marcador registro-clickup fica intacto: o ID "pinx8k2a" ou "PIN-123" não é
// valor e, trocado, a tarefa perderia o limite (spec 091, 3ª rodada).
func mascararCredenciais(texto string) string {
	var b strings.Builder
	ini := 0
	for _, m := range registroClickUp.FindAllStringIndex(texto, -1) {
		b.WriteString(mascararTexto(texto[ini:m[0]]))
		b.WriteString(texto[m[0]:m[1]])
		ini = m[1]
	}
	b.WriteString(mascararTexto(texto[ini:]))
	return b.String()
}

// mascararTexto aplica as duas máscaras a um texto sem marcador.
func mascararTexto(texto string) string {
	t := credencial.ReplaceAllString(mascararSenhas(texto), "$1$2: "+CredencialRemovida)
	return senhaGov.ReplaceAllString(t, "${1}"+CredencialRemovida)
}

// TemCredencial diz se o texto ainda traz o valor de uma credencial (o marcador não conta).
func TemCredencial(texto string) bool {
	return mascararCredenciais(texto) != texto
}

// MascararSenhasExistentes aplica a máscara da indexação (mascararCredenciais) nos trechos já gravados de todos os escritórios e refaz o embedding só dos
// que mudaram, um por vez (VPS de 2 GB). Devolve quantos mudaram. Uso único pelo comando nm mascarar-senhas.
func (s *Servico) MascararSenhasExistentes(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, conteudo FROM trechos_conhecimento WHERE conteudo ~* '(senha|password|passwd|pwd|pass|token|chave|pin|gov\.?br)'`)
	if err != nil {
		return 0, fmt.Errorf("listar trechos com senha: %w", err)
	}
	type trecho struct {
		id       pgtype.UUID
		conteudo string
	}
	lista, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (trecho, error) {
		var t trecho
		return t, r.Scan(&t.id, &t.conteudo)
	})
	if err != nil {
		return 0, fmt.Errorf("listar trechos com senha: %w", err)
	}
	mudaram := 0
	for _, t := range lista {
		novo := mascararCredenciais(t.conteudo)
		if novo == t.conteudo {
			continue
		}
		cctx, cancelar := context.WithTimeout(ctx, time.Minute)
		r, err := s.embedder.Embedar(cctx, []string{novo})
		cancelar()
		if err != nil {
			return mudaram, fmt.Errorf("embedar trecho %s: %w", t.id.String(), traduzir(err))
		}
		if _, err := s.pool.Exec(ctx, `UPDATE trechos_conhecimento SET conteudo = $2, embedding = $3::vector WHERE id = $1`,
			t.id, novo, vetorTexto(r.Vetores[0])); err != nil {
			return mudaram, fmt.Errorf("gravar trecho %s: %w", t.id.String(), err)
		}
		mudaram++
	}
	return mudaram, nil
}

// MascararCredenciais é a máscara da indexação para quem entrega ao modelo texto que não passou por ela, como a tarefa
// do NM lida pela ver_tarefa_clickup (spec 091, 3ª rodada); o dado guardado não muda.
func MascararCredenciais(texto string) string { return mascararCredenciais(texto) }
