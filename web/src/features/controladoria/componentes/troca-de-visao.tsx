import { cn } from "cn";

import { Icone } from "./icones";

export type Visao = "lista" | "grade";

export function TrocaDeVisao({
  visao,
  aoTrocar,
}: {
  visao: Visao;
  aoTrocar: (v: Visao) => void;
}) {
  return (
    <div className="flex shrink-0 items-center gap-0.5 rounded-xl border bg-card p-0.5">
      {(["lista", "grade"] as const).map((v) => (
        <button
          key={v}
          type="button"
          aria-label={v === "lista" ? "Visão em lista" : "Visão em grade"}
          aria-pressed={visao === v}
          onClick={() => aoTrocar(v)}
          className={cn(
            "grid size-8 place-items-center rounded-lg hover:bg-pairar",
            visao === v && "bg-muted",
          )}
        >
          <Icone nome={v} />
        </button>
      ))}
    </div>
  );
}
