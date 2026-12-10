import type { Evento, TipoEvento } from "../../api/eventos";

export const ROTULO_DO_TIPO: Record<TipoEvento, string> = {
  tarefa: "Tarefa",
  ligacao: "Ligação",
  reuniao: "Reunião",
  compromisso: "Compromisso",
  audiencia: "Audiência",
};

export const COR_DO_TIPO: Record<TipoEvento, string> = {
  tarefa: "border-l-primary",
  ligacao: "border-l-canal-acento",
  reuniao: "border-l-atencao",
  compromisso: "border-l-muted-foreground",
  audiencia: "border-l-destructive",
};

export const tipoDe = (evento: Evento): TipoEvento => evento.tipo ?? "tarefa";
