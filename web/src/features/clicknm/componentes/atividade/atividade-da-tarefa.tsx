// aba Atividade da tarefa: comentários e histórico juntos (spec 055, itens 15 e 17)
export function AtividadeDaTarefa({ tarefaId }: { tarefaId: string }) {
  return <section aria-label="Atividade" data-tarefa={tarefaId} />;
}
