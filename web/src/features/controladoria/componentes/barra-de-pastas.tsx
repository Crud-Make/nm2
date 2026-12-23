import { cn } from "cn";
import { useState, type ReactNode } from "react";

import { Esqueleto } from "@/ui/estado";

import { useGrupos, type GrupoCliente } from "../api/grupos";
import { ApagarPastaDeClientes, NomeDaPasta } from "./dialogo-da-pasta";
import { Icone } from "./icones";

// abas no topo da lista, como os segmentos da referência (spec 098): sublinhado na ativa
const ETIQUETA =
  "-mb-px inline-flex h-9 shrink-0 items-center gap-1.5 border-b-2 px-3 text-[13px] transition-colors";
const ATIVA = "border-primary font-medium text-foreground";
const INATIVA =
  "border-transparent text-muted-foreground hover:text-foreground";

interface PropsDaBarra {
  grupo: string | undefined;
  aoEscolher: (grupo: string | undefined) => void;
  admin: boolean;
}

type Dialogo =
  | { tipo: "nova" }
  | { tipo: "renomear"; grupo: GrupoCliente }
  | { tipo: "apagar"; grupo: GrupoCliente };

// pastas de clientes acima da busca: clicar filtra a lista, clicar de novo volta a todos (spec 092)
export function BarraDePastas({ grupo, aoEscolher, admin }: PropsDaBarra) {
  const grupos = useGrupos();
  const [dialogo, setDialogo] = useState<Dialogo>();
  if (grupos.isPending) return <EsqueletoDaBarra />;
  return (
    <nav
      aria-label="Pastas de clientes"
      className="flex flex-wrap items-center border-b"
    >
      <Etiqueta
        ativa={grupo === undefined}
        aoClicar={() => aoEscolher(undefined)}
      >
        <Icone nome="pessoas" classe="size-4" /> Todos os clientes
      </Etiqueta>
      {grupos.isError ? (
        <span
          role="alert"
          className="flex items-center gap-2 text-xs text-destructive"
        >
          Não foi possível carregar as pastas.
          <button
            type="button"
            className="underline"
            onClick={() => void grupos.refetch()}
          >
            Tentar de novo
          </button>
        </span>
      ) : (
        grupos.data.map((g) => (
          <PastaDaBarra
            key={g.id}
            grupo={g}
            ativa={grupo === g.id}
            admin={admin}
            aoClicar={() => aoEscolher(grupo === g.id ? undefined : g.id)}
            aoAcao={setDialogo}
          />
        ))
      )}
      <button
        type="button"
        onClick={() => setDialogo({ tipo: "nova" })}
        className={cn(
          ETIQUETA,
          "border-transparent text-muted-foreground hover:text-primary",
        )}
      >
        <Icone nome="mais" classe="size-3.5" /> Nova pasta
      </button>
      <DialogoDaBarra
        dialogo={dialogo}
        aoFechar={() => setDialogo(undefined)}
        aoApagada={(id) => grupo === id && aoEscolher(undefined)}
      />
    </nav>
  );
}

function DialogoDaBarra({
  dialogo,
  aoFechar,
  aoApagada,
}: {
  dialogo: Dialogo | undefined;
  aoFechar: () => void;
  aoApagada: (id: string) => void;
}) {
  if (dialogo === undefined) return null;
  if (dialogo.tipo === "apagar")
    return (
      <ApagarPastaDeClientes
        grupo={dialogo.grupo}
        aoFechar={aoFechar}
        aoApagar={() => aoApagada(dialogo.grupo.id)}
      />
    );
  return (
    <NomeDaPasta
      grupo={dialogo.tipo === "renomear" ? dialogo.grupo : undefined}
      aoFechar={aoFechar}
    />
  );
}

function Etiqueta({
  ativa,
  aoClicar,
  children,
}: {
  ativa: boolean;
  aoClicar: () => void;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      aria-pressed={ativa}
      onClick={aoClicar}
      className={cn(ETIQUETA, ativa ? ATIVA : INATIVA)}
    >
      {children}
    </button>
  );
}

interface PropsDaPasta {
  grupo: GrupoCliente;
  ativa: boolean;
  admin: boolean;
  aoClicar: () => void;
  aoAcao: (d: Dialogo) => void;
}

function PastaDaBarra({ grupo, ativa, admin, aoClicar, aoAcao }: PropsDaPasta) {
  const [menu, setMenu] = useState(false);
  const escolher = (d: Dialogo) => () => {
    setMenu(false);
    aoAcao(d);
  };
  return (
    <span
      className={cn(
        ETIQUETA,
        "group/aba relative gap-0 px-0",
        ativa ? ATIVA : INATIVA,
      )}
    >
      <button
        type="button"
        aria-pressed={ativa}
        onClick={aoClicar}
        className="flex h-full items-center gap-1.5 pr-1 pl-3"
      >
        <Icone nome="pasta" classe="size-4" />
        {grupo.nome}
        <span className="rounded bg-muted px-1 text-[11px] leading-4 font-normal text-muted-foreground tabular-nums">
          {grupo.clientes ?? 0}
        </span>
      </button>
      <button
        type="button"
        aria-label={`Ações da pasta ${grupo.nome}`}
        aria-expanded={menu}
        onClick={() => setMenu((m) => !m)}
        className="mr-1 grid size-6 place-items-center rounded text-muted-foreground opacity-0 group-hover/aba:opacity-100 hover:bg-pairar hover:text-foreground focus-visible:opacity-100 aria-expanded:opacity-100"
      >
        <Icone nome="menu" classe="size-3.5" />
      </button>
      {menu && (
        <span className="absolute top-full left-0 z-20 mt-1 block w-40 rounded-lg border bg-card p-1 text-foreground shadow-lg">
          <button
            type="button"
            onClick={escolher({ tipo: "renomear", grupo })}
            className={ITEM}
          >
            <Icone nome="caneta" classe="size-3.5" /> Renomear
          </button>
          {admin && (
            <button
              type="button"
              onClick={escolher({ tipo: "apagar", grupo })}
              className={cn(ITEM, "text-destructive")}
            >
              <Icone nome="lixeira" classe="size-3.5" /> Apagar pasta
            </button>
          )}
        </span>
      )}
    </span>
  );
}

const ITEM =
  "flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-pairar";

function EsqueletoDaBarra() {
  return (
    <div role="status" aria-label="Carregando as pastas" className="flex gap-2">
      {["w-32", "w-40", "w-28"].map((w) => (
        <Esqueleto key={w} className={`h-9 ${w} rounded-md`} />
      ))}
    </div>
  );
}
