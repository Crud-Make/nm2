import { cn } from "cn";
import type { ReactNode } from "react";

import { useRotuloDaArea, type PastaDaCarteira } from "../api/clientes";
import { estiloDaPasta, formatarDocumento, iniciais } from "../estilos";
import { Icone } from "./icones";
import {
  ChipDocumentos,
  pendentes,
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

// a pasta na cor da área, em camadas como uma de papel; sem vidro nem degradê (telas.md)
export function PastaNaGrade({
  pasta,
  menu,
  aoAbrir,
}: PropsDaLinha & { menu: ReactNode }) {
  const area = estiloDaPasta(pasta);
  const rotuloDaArea = useRotuloDaArea();
  const faltam = pendentes(pasta);
  return (
    <li className="group flex flex-col gap-2.5">
      <CapaDaPasta pasta={pasta} fundo={area.fundo} aoAbrir={aoAbrir} />
      <div className="flex items-start gap-2 px-0.5">
        <TrocaDeStatus id={pasta.id} nome={pasta.nome} status={pasta.status} />
        <div className="min-w-0 flex-1">
          <NomeQueAbre
            pasta={pasta}
            aoAbrir={aoAbrir}
            classe="block w-full text-sm leading-tight font-medium"
          />
          <p className="mt-0.5 flex items-center gap-1 truncate text-[11px] text-muted-foreground">
            <Icone
              nome={area.icone}
              classe={cn("size-3 shrink-0", area.texto)}
            />
            <span className="truncate">{rotuloDaArea(pasta.area)}</span>
            {faltam > 0 && (
              <>
                <span aria-hidden>·</span>
                <span className="shrink-0 tabular-nums">
                  {faltam} pendente{faltam > 1 ? "s" : ""}
                </span>
              </>
            )}
          </p>
        </div>
        <span className="shrink-0">{menu}</span>
      </div>
    </li>
  );
}

// a pasta inteira abre, com os selos de audiência e prazo por cima (spec 071, cenário 4)
function CapaDaPasta({
  pasta,
  fundo,
  aoAbrir,
}: PropsDaLinha & { fundo: string }) {
  return (
    <button
      type="button"
      aria-label={`Abrir a pasta de ${pasta.nome}`}
      onClick={() => aoAbrir(pasta.id)}
      className="relative block w-full rounded-xl outline-none focus-visible:ring-2 focus-visible:ring-primary"
    >
      <DesenhoDaPasta fundo={fundo} />
      <SinaisDaPasta pasta={pasta} selo />
    </button>
  );
}

function DesenhoDaPasta({ fundo }: { fundo: string }) {
  return (
    <span className="relative block aspect-[7/5] w-full" aria-hidden>
      <span
        className={cn(
          "absolute top-[8%] left-[7%] h-[12%] w-[38%] rounded-t-lg opacity-80",
          fundo,
        )}
      />
      <span
        className={cn(
          "absolute inset-x-[5%] top-[17%] bottom-[8%] rounded-xl opacity-60",
          fundo,
        )}
      />
      <span className="absolute top-[21%] right-[22%] left-[18%] h-[22%] -rotate-2 rounded-sm bg-white/70" />
      <span className="absolute top-[23%] right-[17%] left-[15%] h-[22%] rotate-1 rounded-sm bg-white/90" />
      <span
        className={cn(
          "absolute inset-x-[4%] top-[32%] bottom-[6%] rounded-xl",
          fundo,
        )}
      />
      <span className="absolute inset-x-0 bottom-[14%] text-center text-[11px] font-medium tracking-[0.12em] text-white/60">
        NM ONE
      </span>
    </span>
  );
}
