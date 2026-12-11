import { cn } from "cn";

import type { Modo } from "../api/minutas";

export type Passo = "contexto" | "modelo" | "geracao";

const PASSOS: { id: Passo | "editor"; rotulo: string }[] = [
  { id: "contexto", rotulo: "Contexto" },
  { id: "modelo", rotulo: "Modelo" },
  { id: "geracao", rotulo: "Geração" },
  { id: "editor", rotulo: "Editor" },
];

// o caminho do pedido, igual ao MinutaIA (spec 019, item 18); no Chat termina na conversa
export function Passos({ atual, modo }: { atual: Passo; modo: Modo }) {
  const indice = PASSOS.findIndex((p) => p.id === atual);
  return (
    <div className="space-y-2">
      <p className="text-sm text-muted-foreground">
        Contexto + Modelo = Minuta
      </p>
      <ol className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
        {PASSOS.map((p, i) => (
          <li
            key={p.id}
            aria-current={i === indice ? "step" : undefined}
            className={cn(
              i === indice
                ? "font-semibold text-foreground"
                : "text-muted-foreground",
              i < indice && "line-through decoration-muted-foreground/50",
            )}
          >
            {i + 1}.{" "}
            {p.id === "editor" && modo === "chat" ? "Conversa" : p.rotulo}
          </li>
        ))}
      </ol>
    </div>
  );
}
