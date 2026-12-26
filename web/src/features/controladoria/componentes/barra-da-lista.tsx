import { Button } from "@/ui/button";

import type { Foco, Ordem } from "../api/clientes";
import { rotuloDoFoco } from "./cartoes-do-topo";

// ordem da lista (spec 087, item 4): alfabética por padrão ou a mais nova primeiro
const ORDENS: { valor: Ordem; rotulo: string }[] = [
  { valor: "nome", rotulo: "Nome (A–Z)" },
  { valor: "criacao", rotulo: "Mais recentes" },
];

export function SeletorDeOrdem({
  ordem,
  aoMudar,
}: {
  ordem: Ordem;
  aoMudar: (o: Ordem) => void;
}) {
  return (
    <label className="flex h-8 items-center gap-1.5 rounded-md border border-input bg-card pl-2.5 text-xs text-muted-foreground focus-within:border-ring focus-within:ring-2 focus-within:ring-ring/30">
      Ordem
      <select
        aria-label="Ordem"
        className="h-full rounded-r-md bg-transparent pr-2 text-xs font-medium text-foreground outline-none"
        value={ordem}
        onChange={(e) => {
          const escolhida = ORDENS.find((o) => o.valor === e.target.value);
          if (escolhida !== undefined) aoMudar(escolhida.valor);
        }}
      >
        {ORDENS.map((o) => (
          <option key={o.valor} value={o.valor}>
            {o.rotulo}
          </option>
        ))}
      </select>
    </label>
  );
}

// o recorte do cartão clicado, com o caminho de volta para todas (spec 087, item 3)
export function TituloDoRecorte({
  foco,
  total,
  aoVerTodas,
}: {
  foco: Foco;
  total: number;
  aoVerTodas: () => void;
}) {
  return (
    <div className="flex items-center gap-3">
      <h2 className="text-[13px] font-semibold text-[#001b7f] dark:text-[#9dd5fa]">
        {rotuloDoFoco(foco)}
        <span className="font-normal text-muted-foreground">
          {" · "}
          <span className="tabular-nums">{total}</span>{" "}
          {total === 1 ? "pasta" : "pastas"}
        </span>
      </h2>
      <Button variante="contorno" className="h-7 px-2.5 text-xs" onClick={aoVerTodas}>
        Ver todas
      </Button>
    </div>
  );
}
