import { useDeferredValue, useState } from "react";

import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useBuscaDeProcessos } from "../../api/planilha";
import { numeroCnj } from "../../formatacao";
import { Icone } from "./icones";
import type { Vinculo } from "./use-planilha";

type Props = {
  vinculo: Vinculo | null;
  aoEscolher: (v: Vinculo | null) => void;
  // a área do cálculo, no chip do processo escolhido
  area?: string | undefined;
};

const CHIP =
  "inline-flex items-center gap-1 rounded-full bg-(--calc-gelo-forte) px-2 py-0.5 text-[11px] font-medium text-(--calc-titulo)";

// opcional: o processo do cálculo, para depois anexar o arquivo na pasta do cliente
export function SeletorDeProcesso({ vinculo, aoEscolher, area }: Props) {
  const [busca, setBusca] = useState("");
  if (vinculo !== null) return <Escolhido vinculo={vinculo} area={area} aoTirar={() => aoEscolher(null)} />;
  return (
    <div className="space-y-2">
      <Label htmlFor="calculo-processo" className="sr-only">
        Buscar o processo (opcional)
      </Label>
      <div className="relative">
        <Icone
          nome="busca"
          className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          id="calculo-processo"
          value={busca}
          onChange={(e) => setBusca(e.target.value)}
          placeholder="Buscar processo pelo número ou pela parte"
          className="h-9 pl-8"
        />
      </div>
      <Resultados busca={busca} aoEscolher={aoEscolher} />
    </div>
  );
}

type PropsDoEscolhido = { vinculo: Vinculo; area: string | undefined; aoTirar: () => void };

function Escolhido({ vinculo, area, aoTirar }: PropsDoEscolhido) {
  return (
    <div className="space-y-2">
      <div className="flex h-9 items-center gap-2 rounded-lg border border-input bg-background px-3 text-[13px]">
        <span className="min-w-0 flex-1 truncate tabular-nums" title={vinculo.rotulo}>
          {vinculo.rotulo}
        </span>
        <button
          type="button"
          onClick={aoTirar}
          aria-label="Tirar o processo"
          className="-mr-1 rounded-sm p-1 text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:outline-2 focus-visible:outline-(--calc-acento)"
        >
          <Icone nome="fechar" className="size-3.5" />
        </button>
      </div>
      <p className="flex flex-wrap gap-1.5">
        <span className={CHIP}>
          <Icone nome="pasta" className="size-3" />
          Pasta do cliente
        </span>
        {area !== undefined && <span className={CHIP}>{area}</span>}
      </p>
    </div>
  );
}

function Resultados({ busca, aoEscolher }: { busca: string; aoEscolher: Props["aoEscolher"] }) {
  const termo = useDeferredValue(busca);
  const processos = useBuscaDeProcessos(termo);
  const nota = (texto: string, cor = "text-muted-foreground") => (
    <p className={`text-[11px] ${cor}`}>{texto}</p>
  );
  if (termo.trim().length < 3)
    return nota("Sem processo, o cálculo não vai para a pasta do cliente.");
  if (processos.isPending) return nota("Buscando processos...");
  if (processos.isError) {
    return nota("Não foi possível buscar os processos. Tente de novo.", "text-destructive");
  }
  if (processos.data.length === 0) return nota(`Nenhum processo com “${termo.trim()}”.`);
  return (
    <ul className="max-h-48 divide-y overflow-y-auto rounded-lg border bg-background">
      {processos.data.map((pr) => (
        <ItemDoProcesso key={pr.id} processo={pr} aoEscolher={aoEscolher} />
      ))}
    </ul>
  );
}

type Processo = NonNullable<ReturnType<typeof useBuscaDeProcessos>["data"]>[number];

function ItemDoProcesso({
  processo: pr,
  aoEscolher,
}: {
  processo: Processo;
  aoEscolher: Props["aoEscolher"];
}) {
  const rotulo = [numeroCnj(pr.numeroCnj), pr.cliente?.nome].filter(Boolean).join(" · ");
  return (
    <li>
      <button
        type="button"
        onClick={() => aoEscolher({ processoId: pr.id, clienteId: pr.cliente?.id ?? null, rotulo })}
        className="w-full px-3 py-2 text-left text-[13px] tabular-nums hover:bg-pairar"
      >
        {rotulo}
        {pr.parteContraria !== undefined && (
          <span className="block text-[11px] text-muted-foreground">
            contra {pr.parteContraria}
          </span>
        )}
      </button>
    </li>
  );
}
