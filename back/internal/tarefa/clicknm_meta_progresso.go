package tarefa

// progressoValor é (atual − inicio) / (alvo − inicio) preso entre 0 e 1; vale para a meta de reduzir (alvo < inicio).
// Com alvo igual ao início, só o atual no alvo conta como feito.
func progressoValor(inicio, alvo, atual float64) float64 {
	if alvo == inicio {
		if atual == alvo {
			return 1
		}
		return 0
	}
	return entreZeroEUm((atual - inicio) / (alvo - inicio))
}

// progressoFeito é o sim/não: 0 ou 1.
func progressoFeito(feito bool) float64 {
	if feito {
		return 1
	}
	return 0
}

// progressoTarefas é as concluídas sobre o total; sem tarefa visível, 0.
func progressoTarefas(concluidas, total int) float64 {
	if total == 0 {
		return 0
	}
	return entreZeroEUm(float64(concluidas) / float64(total))
}

// progressoMeta é a média dos alvos; sem alvo, 0.
func progressoMeta(alvos []AlvoMeta) float64 {
	if len(alvos) == 0 {
		return 0
	}
	var soma float64
	for _, a := range alvos {
		soma += a.Progresso
	}
	return soma / float64(len(alvos))
}

func entreZeroEUm(v float64) float64 {
	return min(max(v, 0), 1)
}
