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
var senhaAnotada = regexp.MustCompile(`(?i)(\b(?:senha|password|passwd|pwd)\b[^\n:=]{0,30}?[ \t]*[:=][ \t]*)` + valorAnotado)

// valorAnotado é o valor depois do rótulo; a marca solta no meio ("- x", "> x", a cerca do bloco de código) sai junto, senão
// ela seria tomada pelo valor.
const valorAnotado = `(?:[^\s\wÀ-ú]+\s+)*\S+`

const protegida = "[protegida]"

// mascararSenhas troca o valor de cada senha anotada no texto por [protegida]; é idempotente.
func mascararSenhas(texto string) string {
	return senhaAnotada.ReplaceAllString(texto, "${1}"+protegida)
}

// credencial é o mesmo padrão da sanitização do acervo (agente/acervo, semCredencial): "senha: valor", "token=valor",
// "chave do PJe - valor" e afins. Copiado, não importado: o conhecimento não depende do agente (spec 091, item 8).
// pass, pin e chave valem só como palavra inteira ou com número ou "_": "polo passivo: Banco" e "Pinheiro - Recurso" não
// são credencial. "Chaves" é também sobrenome: só com ":" ou "=".
var credencial = regexp.MustCompile(`(?i)\b(?:(senha|password|token|login\s*/\s*senha|(?:pass(?:code|key|phrase)?|pin|chave)(?:[\d_]|\b))` +
	`(\s*(?:do|da|de)?\s*[\wÀ-ú.]{0,20})?\s*[:=–-]|(chaves)\s*[:=])\s*` + valorAnotado)

// loginESenha pega os dois valores de "login / senha: usuário / senha"; credencial, sozinha, tiraria só o usuário.
var loginESenha = regexp.MustCompile(`(?i)(\blogin\s*(?:/|e)\s*senha\b[^\n:=–-]{0,30}[:=–-]\s*)[^\s/]+\s*/\s*\S+`)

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

// mascararTexto aplica as máscaras a um texto sem marcador; sem credencial ele volta como veio.
func mascararTexto(texto string) string {
	simples := semEnfase(texto)
	if limpo := trocarValores(simples); limpo != simples {
		return limpo
	}
	return texto
}

func trocarValores(texto string) string {
	t := loginESenha.ReplaceAllString(texto, "${1}"+CredencialRemovida)
	t = credencial.ReplaceAllString(mascararSenhas(t), "$1$2$3: "+CredencialRemovida)
	return senhaGov.ReplaceAllString(t, "${1}"+CredencialRemovida)
}

// enfase é a marcação do markdown dentro da linha; o asterisco de lista do começo (grupo 1) fica.
var enfase = regexp.MustCompile("(^\\s*\\*\\s+)|[*`~]+|\\b_+|_+\\b")

// semEnfase tira o negrito da linha com credencial, ou com o rótulo à espera do valor na de baixo: em "**Senha:** x" os
// asteriscos ficariam entre o rótulo e o valor, e a senha passaria.
func semEnfase(texto string) string {
	linhas := strings.Split(texto, "\n")
	for i, linha := range linhas {
		simples := enfase.ReplaceAllString(linha, "${1}")
		if simples != linha && trocarValores(simples+" x") != simples+" x" {
			linhas[i] = simples
		}
	}
	return strings.Join(linhas, "\n")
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
