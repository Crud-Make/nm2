import { cn } from "cn";

export type Etapa = "fotografar" | "ajustar" | "guardar";

const ETAPAS: { id: Etapa; rotulo: string }[] = [
  { id: "fotografar", rotulo: "Fotografar" },
  { id: "ajustar", rotulo: "Ajustar" },
  { id: "guardar", rotulo: "Guardar" },
];

// Fotografar → Ajustar → Guardar, sempre visíveis no topo (NM ONE EscanerDocumento.tsx:58).
export function Passos({ atual }: { atual: Etapa }) {
  const indice = ETAPAS.findIndex((e) => e.id === atual);
  return (
    <>
      <ol className="hidden items-center sm:flex" aria-label="Passos">
        {ETAPAS.map((e, i) => (
          <li
            key={e.id}
            className="flex items-center"
            aria-current={i === indice ? "step" : undefined}
          >
            <span
              className={cn(
                "grid h-6 w-6 place-items-center rounded-full text-[11px] font-semibold",
                i < indice && "bg-primary/15 text-primary",
                i === indice && "bg-primary text-primary-foreground",
                i > indice && "bg-muted text-muted-foreground",
              )}
            >
              {i < indice ? "✓" : i + 1}
            </span>
            <span
              className={cn(
                "ml-1.5 text-xs",
                i === indice ? "font-medium text-foreground" : "text-muted-foreground",
              )}
            >
              {e.rotulo}
            </span>
            {i < ETAPAS.length - 1 && <span className="mx-2.5 h-px w-6 bg-border" />}
          </li>
        ))}
      </ol>
      <span className="text-[11px] text-muted-foreground tabular-nums sm:hidden">
        Passo {indice + 1} de 3
      </span>
    </>
  );
}
