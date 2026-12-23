import { cn } from "cn";

import type { Ambiente } from "./use-ambiente";
import { Icone } from "./icones";
import { MenuSuspenso } from "./menu-suspenso";

const AREAS: { valor: Ambiente; nome: string; icone: "balanca" | "predio" }[] = [
  { valor: "juridico", nome: "Jurídico", icone: "balanca" },
  { valor: "empresarial", nome: "Empresarial", icone: "predio" },
];

const ACESO = "bg-[#2864FF] font-medium text-white shadow-[inset_0_1px_0_hsl(0_0%_100%/0.22)]";
const CAIXA = "rounded-xl border border-[hsl(210_25%_92%/0.1)] bg-[hsl(210_25%_92%/0.06)]";

interface Props {
  ambiente: Ambiente;
  recolhido: boolean;
  aoTrocar: (ambiente: Ambiente) => void;
}

export function SeletorDeAmbiente({ ambiente, recolhido, aoTrocar }: Props) {
  const atual = AREAS.find((area) => area.valor === ambiente) ?? AREAS[0];
  return (
    <>
      <div
        role="tablist"
        aria-label="Ambiente da plataforma"
        className={cn("flex w-full items-center gap-1 p-1", CAIXA, recolhido && "md:hidden")}
      >
        {AREAS.map((area) => (
          <Aba key={area.valor} area={area} ativa={ambiente === area.valor} aoTrocar={aoTrocar} />
        ))}
      </div>
      {atual && (
        <SeletorRecolhido
          atual={atual}
          ambiente={ambiente}
          recolhido={recolhido}
          aoTrocar={aoTrocar}
        />
      )}
    </>
  );
}

function Aba({
  area,
  ativa,
  aoTrocar,
}: {
  area: (typeof AREAS)[number];
  ativa: boolean;
  aoTrocar: (ambiente: Ambiente) => void;
}) {
  return (
    <button
      type="button"
      role="tab"
      aria-selected={ativa}
      title={area.nome}
      onClick={() => aoTrocar(area.valor)}
      className={cn(
        "inline-flex h-7 min-w-0 flex-1 items-center justify-center gap-1.5 rounded-lg px-2 text-xs",
        ativa
          ? ACESO
          : "text-[hsl(210_25%_92%/0.65)] hover:bg-[hsl(210_25%_92%/0.07)] hover:text-[hsl(210_25%_92%)]",
      )}
    >
      <Icone nome={area.icone} classe="size-3.5 shrink-0" />
      <span className="truncate">{area.nome}</span>
    </button>
  );
}

function SeletorRecolhido({
  atual,
  ambiente,
  recolhido,
  aoTrocar,
}: {
  atual: (typeof AREAS)[number];
  ambiente: Ambiente;
  recolhido: boolean;
  aoTrocar: (ambiente: Ambiente) => void;
}) {
  return (
    <MenuSuspenso
      rotulo={`Ambiente ${atual.nome}. Trocar de ambiente`}
      lado="direita"
      classeDoBloco={cn("hidden", recolhido && "md:block")}
      classe={cn("mx-auto grid size-9 place-items-center rounded-[10px]", ACESO)}
      icone={<Icone nome={atual.icone} classe="size-[18px] shrink-0" />}
    >
      {(fechar) => (
        <ListaDeAmbientes
          ambiente={ambiente}
          aoTrocar={(novo) => {
            aoTrocar(novo);
            fechar();
          }}
        />
      )}
    </MenuSuspenso>
  );
}

function ListaDeAmbientes({
  ambiente,
  aoTrocar,
}: {
  ambiente: Ambiente;
  aoTrocar: (ambiente: Ambiente) => void;
}) {
  return (
    <>
      <p className="px-2 py-1.5 text-[11px] text-muted-foreground">Ambiente</p>
      {AREAS.map((area) => (
        <button
          key={area.valor}
          type="button"
          role="menuitemradio"
          aria-checked={ambiente === area.valor}
          className="flex h-8 w-full items-center gap-2 rounded-lg px-2 text-left text-sm hover:bg-pairar"
          onClick={() => aoTrocar(area.valor)}
        >
          <Icone nome={area.icone} classe="size-3.5 shrink-0" />
          {area.nome}
          {ambiente === area.valor && <Icone nome="ok" classe="ml-auto size-3.5 shrink-0" />}
        </button>
      ))}
    </>
  );
}
