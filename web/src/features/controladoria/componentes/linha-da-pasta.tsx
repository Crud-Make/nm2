import { cn } from "cn";
import type { ReactNode } from "react";

import { useRotuloDaArea, type PastaDaCarteira } from "../api/clientes";
import { estiloDaPasta, formatarDocumento, iniciais } from "../estilos";
import { Icone } from "./icones";
import {
  ChipDocumentos,
  QuandoMudou,
  SinaisDaPasta,
} from "./marcas-da-pasta";
import { ProximaProvidencia } from "./proxima-providencia";
import { TrocaDeStatus } from "./troca-de-status";

// a linha inteira abre a pasta (spec 071, cenário 3); o nome é o botão para quem usa o teclado
function NomeQueAbre({
  pasta,
  aoAbrir,
  classe,
}: PropsDaLinha & { classe: string }) {
  return (
    <button
      type="button"
      onClick={(e) => {
        e.stopPropagation();
        aoAbrir(pasta.id);
      }}
      className={cn("truncate text-left hover:underline", classe)}
    >
      {pasta.nome}
    </button>
  );
}

interface PropsDaLinha {
  pasta: PastaDaCarteira;
  aoAbrir: (id: string) => void;
}

function Responsaveis({ pasta }: { pasta: PastaDaCarteira }) {
  const pessoas = [
    pasta.advogado && { ...pasta.advogado, papel: "Advogado" },
    pasta.estagiario && { ...pasta.estagiario, papel: "Estagiário" },
  ].filter((p) => p !== undefined);
  if (pessoas.length === 0) {
    return (
      <span
        title="Sem responsável definido"
        className="grid size-7 shrink-0 place-items-center rounded-full border border-dashed"
      >
        <Icone nome="pessoas" classe="size-3 text-muted-foreground" />
      </span>
    );
  }
  return (
    <span className="flex shrink-0 -space-x-2">
      {pessoas.map((p) => (
        <span
          key={`${p.papel}-${p.id}`}
          title={`${p.papel}: ${p.nome}`}
          className="grid size-7 place-items-center rounded-full bg-canal-acento-suave text-[10px] font-semibold text-primary ring-2 ring-card"
        >
          {iniciais(p.nome)}
        </span>
      ))}
    </span>
  );
}

function AreaCpfProcessos({ pasta }: { pasta: PastaDaCarteira }) {
  const area = estiloDaPasta(pasta);
  const rotuloDaArea = useRotuloDaArea();
  return (
    <span className="hidden min-w-0 flex-1 items-center gap-1.5 truncate text-[11px] text-muted-foreground lg:flex">
      <Icone nome={area.icone} classe={cn("size-3 shrink-0", area.texto)} />
      <span className="truncate">{rotuloDaArea(pasta.area)}</span>
      <span className="shrink-0 text-muted-foreground/40">·</span>
      <span className="truncate tabular-nums">
        {formatarDocumento(pasta.cpfCnpj)}
      </span>
      {pasta.processos > 0 && (
        <>
          <span className="shrink-0 text-muted-foreground/40">·</span>
          <span
            className="flex shrink-0 items-center gap-1 tabular-nums"
            title="Processos"
          >
            <Icone nome="martelo" classe="size-3" />
            {pasta.processos}
          </span>
        </>
      )}
    </span>
  );
}

export function LinhaDaPasta({
  pasta,
  menu,
  aoAbrir,
}: PropsDaLinha & { menu: ReactNode }) {
  const area = estiloDaPasta(pasta);
  return (
    <li
      onClick={() => aoAbrir(pasta.id)}
      className="group relative flex cursor-pointer items-center gap-3 px-4 py-2.5 hover:bg-pairar"
    >
      <span
        className={cn(
          "absolute inset-y-1.5 left-0 w-[2px] rounded-full opacity-70",
          area.trilho,
        )}
      />
      <TrocaDeStatus id={pasta.id} nome={pasta.nome} status={pasta.status} />
      <NomeQueAbre
        pasta={pasta}
        aoAbrir={aoAbrir}
        classe="max-w-[240px] shrink-0 text-sm font-medium"
      />
      <SinaisDaPasta pasta={pasta} />
      <AreaCpfProcessos pasta={pasta} />
      <span className="flex-1 lg:hidden" />
      <ProximaProvidencia pasta={pasta} />
      <ChipDocumentos pasta={pasta} />
      <Responsaveis pasta={pasta} />
      <QuandoMudou pasta={pasta} />
      <span className="shrink-0">{menu}</span>
    </li>
  );
}
