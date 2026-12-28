package historico

import (
	"bytes"
	"crypto/md5" //nolint:gosec // md5 só confere com a conferência independente do Thiago, não protege nada
	"crypto/sha256"
	"encoding/hex"
	"slices"
)

// chaves são as 15 chaves do arquivo, na ordem da spec ("Estrutura real do arquivo").
var chaves = []string{
	"clickup_id", "titulo", "espaco", "pasta", "lista", "status_historico", "prioridade_historica",
	"inicio_historico", "prazo_historico", "arquivada_historico", "metadados_parciais", "link_original", "fonte",
	"validacao_operacional", "responsaveis_historicos",
}

const maxProblemas = 200 // maxItems do contrato

// Esperado são os valores da conferência independente que o admin informa.
type Esperado struct {
	Tamanho     int64
	MD5, SHA256 string
}

// Problema é uma linha rejeitada; nunca traz o valor da linha.
type Problema struct {
	Linha  int    `json:"linha"`
	Campo  string `json:"campo,omitempty"`
	Motivo string `json:"motivo"`
}

// hashes calcula md5 e sha256 em hex sobre os bytes crus.
func hashes(dados []byte) (md5hex, sha string) {
	m := md5.Sum(dados) //nolint:gosec // ver o import
	s := sha256.Sum256(dados)
	return hex.EncodeToString(m[:]), hex.EncodeToString(s[:])
}

// conferirArquivo compara tamanho, md5 e sha256 com o esperado; qualquer diferença é problema da linha 0.
func conferirArquivo(dados []byte, e Esperado) []Problema {
	md5hex, sha := hashes(dados)
	var p []Problema
	if int64(len(dados)) != e.Tamanho {
		p = append(p, Problema{Campo: "tamanhoEsperado", Motivo: "tamanho diferente do esperado"})
	}
	if md5hex != e.MD5 {
		p = append(p, Problema{Campo: "md5Esperado", Motivo: "md5 diferente do esperado"})
	}
	if sha != e.SHA256 {
		p = append(p, Problema{Campo: "sha256Esperado", Motivo: "sha256 diferente do esperado"})
	}
	return p
}

// dividirLinhas separa por \n; o \n final não cria linha. Linha vazia no meio continua, para virar problema.
func dividirLinhas(dados []byte) [][]byte {
	dados = bytes.TrimSuffix(dados, []byte("\n"))
	if len(dados) == 0 {
		return nil
	}
	return bytes.Split(dados, []byte("\n"))
}

func chaveConhecida(k string) bool { return slices.Contains(chaves, k) }
