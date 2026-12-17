import type { AudienciaDaLista } from "../../rotulos";

// lugar do Caco na tela de audiências (spec 080, item 7); o agente do Caco escreve o bloco de verdade
export function BlocoDoCaco({ audiencias }: { audiencias: AudienciaDaLista[] }) {
  return <section aria-label="Caco" data-audiencias={audiencias.length} />;
}
