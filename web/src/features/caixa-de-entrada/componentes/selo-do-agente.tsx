import type { ConversaResumo } from "@/api/tipos";

type Agente = NonNullable<ConversaResumo["agente"]>;

// o agente criado que atende, discreto como as etiquetas; sem agente é o Atendimento automático e nada aparece (spec 029)
export function SeloDoAgente({ agente }: { agente: Agente }) {
  return (
    <span className="inline-flex h-[18px] max-w-32 shrink-0 items-center gap-1 truncate rounded px-1.5 text-[11px] ring-1 ring-border ring-inset">
      <span className="text-muted-foreground">Agente</span>
      <span className="truncate font-medium text-texto-2">{agente.nome}</span>
    </span>
  );
}
