import type { ConversaResumo } from "@/api/tipos";

type Agente = NonNullable<ConversaResumo["agente"]>;

// o agente criado que atende, discreto como as etiquetas; sem agente é o Atendimento automático e nada aparece (spec 029)
export function SeloDoAgente({ agente }: { agente: Agente }) {
  return (
    <span className="inline-flex h-[18px] max-w-32 min-w-0 shrink items-center gap-1 overflow-hidden rounded px-1.5 text-[11px] ring-1 ring-border ring-inset">
      <span className="shrink-0 text-muted-foreground">Agente</span>
      <span className="truncate font-medium text-texto-2">{agente.nome}</span>
    </span>
  );
}
