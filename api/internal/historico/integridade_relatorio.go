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
