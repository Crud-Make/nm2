import { useState } from "react";

import { Button } from "@/ui/button";

import type { Movimentacao } from "../tipos";
import { ItemDaLinha } from "./item-da-linha";
import { LancarMovimentacao } from "./lancar-movimentacao";

interface Props {
  processoId: string;
  itens: Movimentacao[];
}

// e-mail e manual juntas, a mais recente primeiro (o servidor já manda na ordem)
export function LinhaDoTempo({ processoId, itens }: Props) {
  const [lancando, setLancando] = useState(false);
  return (
    <section aria-label="Linha do tempo" className="space-y-3">
      <div className="flex items-center justify-between gap-2">
        <h3 className="text-sm font-semibold">Linha do tempo</h3>
        {!lancando && (
          <Button variante="contorno" className="h-8" onClick={() => setLancando(true)}>
            Lançar movimentação
          </Button>
        )}
      </div>
      {lancando && (
        <LancarMovimentacao processoId={processoId} aoFechar={() => setLancando(false)} />
      )}
      {itens.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          Nenhuma movimentação ainda. Elas chegam pelo e-mail do tribunal ou pelo botão Lançar
          movimentação.
        </p>
      ) : (
        <ol className="divide-y border-y">
          {itens.map((m) => (
            <ItemDaLinha key={m.id} movimentacao={m} />
          ))}
        </ol>
      )}
    </section>
  );
}
