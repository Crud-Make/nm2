import { useId } from "react";

import type { AudienciaDaLista } from "../../rotulos";
import { CabecalhoDoCaco } from "../caco/bloco-do-caco";
import { PedidoDoCaco } from "../caco/pedido-do-caco";

// spec 079, cenários 4 a 6, e spec 080, item 7: o Caco na gaveta, com a audiência já escolhida
export function PreparoDaGaveta({ a }: { a: AudienciaDaLista }) {
  const titulo = useId();
  return (
    <section
      aria-labelledby={titulo}
      className="caco space-y-3 border-t border-(--caco-borda) pt-4"
    >
      <CabecalhoDoCaco id={titulo} />
      <PedidoDoCaco a={a} />
    </section>
  );
}
