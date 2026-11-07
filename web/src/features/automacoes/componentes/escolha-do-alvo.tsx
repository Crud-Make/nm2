import { cn } from "cn";

import type { Alvo } from "../regra";

const ALVOS: readonly (readonly [Alvo, string])[] = [
  ["conversa", "Conversa"],
  ["tarefa", "Tarefa"],
];

// só ao criar: o alvo não muda depois de salvo, e trocar recomeça gatilho, condições e ações
export function EscolhaDoAlvo({ valor, aoMudar }: { valor: Alvo; aoMudar: (a: Alvo) => void }) {
  return (
    <fieldset className="space-y-1.5">
      <legend className="text-sm font-medium">A regra age sobre</legend>
      <div role="radiogroup" aria-label="Alvo da regra" className="flex gap-1">
        {ALVOS.map(([alvo, rotulo]) => (
          <button
            key={alvo}
            type="button"
            role="radio"
            aria-checked={valor === alvo}
            onClick={() => valor !== alvo && aoMudar(alvo)}
            className={cn(
              "h-8 rounded-md border px-3 text-sm",
              valor === alvo ? "border-foreground font-medium" : "text-muted-foreground",
            )}
          >
            {rotulo}
          </button>
        ))}
      </div>
    </fieldset>
  );
}
