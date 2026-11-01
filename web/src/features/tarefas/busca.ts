export interface BuscaDeTarefas {
  aberto?: string;
}

// /tarefas?aberto=<id> abre a tarefa; os avisos da Central apontam para cá
export function validarBuscaDeTarefas(busca: Record<string, unknown>): BuscaDeTarefas {
  const aberto = busca.aberto;
  return { aberto: typeof aberto === "string" && aberto !== "" ? aberto : undefined };
}
