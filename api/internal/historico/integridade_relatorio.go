package historico

// Relatorio é o schema RelatorioFotografia do contrato.
type Relatorio struct {
	Fotografia         Fotografia        `json:"fotografia"`
	RepetidosIdenticos int               `json:"repetidosIdenticos"`
	Chaves             []InventarioChave `json:"chaves"`
	Datas              DatasLidas        `json:"datas"`
	Sanitizados        []CampoSanitizado `json:"sanitizados"`
	ARevisar           int               `json:"aRevisar"`
	Problemas          []Problema        `json:"problemas"`
	// Linhas e IDsDistintos vão para a fotografia; não saem soltos no JSON.
	Linhas       int `json:"-"`
	IDsDistintos int `json:"-"`
}

// InventarioChave conta uma das 15 chaves: em quantas linhas apareceu, quantas nulas e os tipos.
type InventarioChave struct {
	Nome      string         `json:"nome"`
	Presentes int            `json:"presentes"`
	Nulos     int            `json:"nulos"`
	Tipos     map[string]int `json:"tipos"`
}

// DatasLidas conta início e prazo: lidas no layout e as que ficaram só em texto.
type DatasLidas struct {
	Lidas   int `json:"lidas"`
	EmTexto int `json:"emTexto"`
}

// CampoSanitizado é a linha e o caminho do campo trocado; o valor nunca sai.
type CampoSanitizado struct {
	Linha int    `json:"linha"`
	Campo string `json:"campo"`
}

func novoRelatorio() Relatorio {
	r := Relatorio{Chaves: make([]InventarioChave, len(chaves)), Sanitizados: []CampoSanitizado{}, Problemas: []Problema{}}
	for i, k := range chaves {
		r.Chaves[i] = InventarioChave{Nome: k, Tipos: map[string]int{}}
	}
	return r
}

func (r *Relatorio) contarChaves(valores map[string]any) {
	for i := range r.Chaves {
		v, ok := valores[r.Chaves[i].Nome]
		if !ok {
			continue
		}
		r.Chaves[i].Presentes++
		if v == nil {
			r.Chaves[i].Nulos++
		}
		r.Chaves[i].Tipos[nomeTipo(v)]++
	}
}

func (r *Relatorio) contarDatas(textos ...*string) {
	for _, t := range textos {
		switch situacaoData(t) {
		case situacaoValido:
			r.Datas.Lidas++
		case situacaoNaoData:
			r.Datas.EmTexto++
		}
	}
}

// RelatorioRejeitado é a resposta 422 do arquivo recusado: o que foi calculado sobre os bytes e os problemas. Nada foi
// gravado, por isso não leva id, estado nem fotografia (spec 094, Fase 2, item 5).
type RelatorioRejeitado struct {
	Rejeitado          bool              `json:"rejeitado"`
	Arquivo            ArquivoRejeitado  `json:"arquivo"`
	RepetidosIdenticos int               `json:"repetidosIdenticos"`
	Chaves             []InventarioChave `json:"chaves"`
	Problemas          []Problema        `json:"problemas"`
}

// ArquivoRejeitado é o calculado sobre os bytes recebidos.
type ArquivoRejeitado struct {
	NomeArquivo  *string `json:"nomeArquivo"`
	TamanhoBytes int64   `json:"tamanhoBytes"`
	MD5          string  `json:"md5"`
	SHA256       string  `json:"sha256"`
	Linhas       int     `json:"linhas"`
}

// rejeitado tira do relatório da carga recusada só o que o contrato do 422 descreve; a fotografia calculada
// (sem id) serve apenas de origem para os números do arquivo.
func (r Relatorio) rejeitado() RelatorioRejeitado {
	f := r.Fotografia
	a := ArquivoRejeitado{TamanhoBytes: f.TamanhoBytes, MD5: f.MD5, SHA256: f.SHA256, Linhas: f.Linhas}
	if f.NomeArquivo != "" {
		a.NomeArquivo = &f.NomeArquivo
	}
	out := RelatorioRejeitado{Rejeitado: true, Arquivo: a, RepetidosIdenticos: r.RepetidosIdenticos,
		Chaves: r.Chaves, Problemas: r.Problemas}
	if out.Chaves == nil {
		out.Chaves = []InventarioChave{}
	}
	if out.Problemas == nil {
		out.Problemas = []Problema{}
	}
	return out
}
