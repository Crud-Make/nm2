import type { components } from "@/api/esquema";

type AnexoTarefa = components["schemas"]["AnexoTarefa"];

// anexos da tarefa; a lista vem da ficha (TarefaCompleta.anexos), spec 055, item 16
export function AnexosDaTarefa({ tarefaId, anexos }: { tarefaId: string; anexos: AnexoTarefa[] }) {
  return <section aria-label="Anexos" data-tarefa={tarefaId} data-total={anexos.length} />;
}
