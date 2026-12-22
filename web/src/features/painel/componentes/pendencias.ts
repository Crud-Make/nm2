import type { PainelJuridico } from "../api/juridico";

export type Tarefa = PainelJuridico["tarefas"][number];

export interface Fatais {
  vencidos: Tarefa[];
  proximos: Tarefa[];
}

function porPrazo(a: Tarefa, b: Tarefa): number {
  if (a.prazo === undefined) return b.prazo === undefined ? 0 : 1;
  if (b.prazo === undefined) return -1;
  return Date.parse(a.prazo) - Date.parse(b.prazo);
}

export function pendentes(tarefas: readonly Tarefa[]): Tarefa[] {
  return tarefas.filter((t) => t.status !== "concluida").sort(porPrazo);
}

// prazo fatal (045-A): não concluída, vencida ou em até 48 h; o servidor marca, a tela só separa vencido de próximo
export function prazosFatais(tarefas: readonly Tarefa[], agora: Date): Fatais {
  const fatais = pendentes(tarefas).filter((t) => t.prazoFatal && t.prazo !== undefined);
  const limite = agora.getTime();
  return {
    vencidos: fatais.filter((t) => Date.parse(t.prazo ?? "") < limite),
    proximos: fatais.filter((t) => Date.parse(t.prazo ?? "") >= limite),
  };
}

export function linkDaTarefa(id: string): string {
  return `/tarefas?aberto=${id}`;
}
