import { cn } from "cn";

import type { ItemBarema } from "../api/barema";
import { Icone } from "./icones";

// clicar alterna pendente ↔ recebido (NM ONE ClientePastaPage.tsx:420-431, cenário 28)
export function ItemDoBarema({
  item,
  aoMarcar,
  ocupado,
}: {
  item: ItemBarema;
  aoMarcar: (status: ItemBarema["status"]) => void;
  ocupado: boolean;
}) {
  const recebido = item.status === "recebido";
  return (
    <button
      type="button"
      role="checkbox"
      aria-checked={recebido}
      disabled={ocupado}
      onClick={() => aoMarcar(recebido ? "pendente" : "recebido")}
      className="group flex w-full items-center gap-2 py-0.5 text-left disabled:opacity-60"
    >
      {recebido ? (
        <span
          className="grid size-4 shrink-0 place-items-center rounded-full bg-emerald-500 text-white" /* unslop-ignore: marcador de checklist é círculo, como no NM ONE */
        >
          <Icone nome="ok" classe="size-3" />
        </span>
      ) : (
        <span
          className="size-4 shrink-0 rounded-full border-2 border-muted-foreground group-hover:border-primary" /* unslop-ignore: marcador de checklist é círculo */
        />
      )}
      <span
        className={cn(
          "text-sm",
          recebido && "text-muted-foreground line-through",
        )}
      >
        {item.rotulo}
      </span>
    </button>
  );
}
