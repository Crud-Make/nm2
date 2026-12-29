package calculo

// ErroDeCampo é a entrada inválida que volta 422 com o campo.
type ErroDeCampo struct {
	Campo  string
	Motivo string
}

func (e *ErroDeCampo) Error() string { return e.Campo + ": " + e.Motivo }
