package historico

import (
	"bytes"
	"slices"
	"time"
)

// registro é a cópia sanitizada de uma linha, pronta para gravar.
type registro struct {
	linha                         int
	idExterno                     string
	dados                         []byte // JSON sanitizado canônico
	hmacOriginal, hashLinha       string
	camposSanitizados, ausentes   []string
	aRevisar                      bool
	titulo, espaco, pasta, lista  *string
	status, prioridade, arquivada *string
	inicioTexto, prazoTexto       *string
	inicioEm, prazoEm             *time.Time
	metadados                     []byte // metadados_parciais como veio (sanitizado); nil se ausente
	link, fonte, validacao        *string
	responsaveis                  []string // nil = nulo ou ausente; vazio = lista vazia
}

// lote é o arquivo lido: registros distintos e o relatório (sem problemas = íntegro).
type lote struct {
	registros []registro
	relatorio Relatorio
	chaveHMAC []byte // HMAC da linha original; nunca sha256 cru (migration 0236)
}

// lerLote confere o arquivo inteiro; qualquer problema rejeita a versão (o relatório diz linha e chave). chaveHMAC
// calcula o hmac_linha_original de cada linha.
func lerLote(dados []byte, e Esperado, chaveHMAC []byte) lote {
	l := lote{relatorio: novoRelatorio(), chaveHMAC: chaveHMAC}
	l.problema(conferirArquivo(dados, e)...)
	vistos := map[string][]byte{} // id -> conteúdo canônico da primeira linha
	for i, crua := range dividirLinhas(dados) {
		lida, probs := lerLinha(i+1, crua)
		if len(probs) > 0 {
			l.problema(probs...)
			continue
		}
		can := canonico(lida.valores)
		if antes, ok := vistos[lida.id]; ok {
			if bytes.Equal(antes, can) {
				l.relatorio.RepetidosIdenticos++
			} else {
				l.problema(Problema{Linha: lida.numero, Campo: "clickup_id", Motivo: "clickup_id repetido com conteúdo diferente"})
			}
			continue
		}
		vistos[lida.id] = can
		l.relatorio.contarChaves(lida.valores)
		l.registros = append(l.registros, l.montar(lida))
	}
	l.relatorio.Linhas = len(dividirLinhas(dados))
	l.relatorio.IDsDistintos = len(vistos)
	if len(l.relatorio.Problemas) > maxProblemas {
		l.relatorio.Problemas = l.relatorio.Problemas[:maxProblemas]
	}
	return l
}

func (l *lote) problema(p ...Problema) { l.relatorio.Problemas = append(l.relatorio.Problemas, p...) }

// montar sanitiza a linha e tira as colunas da cópia sanitizada.
func (l *lote) montar(lida linhaLida) registro {
	s := sanitizarLinha(lida.valores)
	slices.Sort(s.campos)
	v := lida.valores
	r := registro{
		linha: lida.numero, idExterno: lida.id, hmacOriginal: hmacHex(l.chaveHMAC, lida.crua),
		camposSanitizados: s.campos, aRevisar: s.aRevisar,
		titulo: texto(v, "titulo"), espaco: texto(v, "espaco"), pasta: texto(v, "pasta"), lista: texto(v, "lista"),
		status: texto(v, "status_historico"), prioridade: texto(v, "prioridade_historica"),
		arquivada: texto(v, "arquivada_historico"), inicioTexto: texto(v, "inicio_historico"),
		prazoTexto: texto(v, "prazo_historico"), link: texto(v, "link_original"), fonte: texto(v, "fonte"),
		validacao: texto(v, "validacao_operacional"), responsaveis: textos(v["responsaveis_historicos"]),
	}
	r.dados = canonico(v)
	r.hashLinha = sha256Hex(r.dados)
	r.inicioEm, r.prazoEm = lerData(r.inicioTexto), lerData(r.prazoTexto)
	if m, ok := v["metadados_parciais"]; ok {
		r.metadados = canonicoValor(m)
	}
	for _, k := range chaves {
		if _, ok := v[k]; !ok {
			r.ausentes = append(r.ausentes, k)
		}
	}
	l.relatorio.contarDatas(r.inicioTexto, r.prazoTexto)
	for _, c := range s.campos {
		l.relatorio.Sanitizados = append(l.relatorio.Sanitizados, CampoSanitizado{Linha: lida.numero, Campo: c})
	}
	if s.aRevisar {
		l.relatorio.ARevisar++
	}
	return r
}

func texto(v map[string]any, k string) *string {
	if s, ok := v[k].(string); ok {
		return &s
	}
	return nil
}

func textos(v any) []string {
	lista, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(lista))
	for _, item := range lista {
		out = append(out, item.(string)) //nolint:forcetypeassert // tipoAceito já garantiu lista de textos
	}
	return out
}
