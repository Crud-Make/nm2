import { cn } from "cn";
import type { ReactNode } from "react";

import { AvatarDaPessoa } from "@/ui/avatar-da-pessoa";

import { useRotuloDaArea, type PastaDaCarteira } from "../api/clientes";
import { estiloDaPasta, formatarDocumento } from "../estilos";
import { Icone } from "./icones";
import { ChipDocumentos, QuandoMudou, SinaisDaPasta } from "./marcas-da-pasta";
import { ProximaProvidencia } from "./proxima-providencia";
import { TrocaDeStatus } from "./troca-de-status";

interface PropsDaLinha {
  pasta: PastaDaCarteira;
  aoAbrir: (id: string) => void;
}

// a linha inteira abre a pasta (spec 071, cenário 3); o nome é o botão para quem usa o teclado
function NomeQueAbre({ pasta, aoAbrir }: PropsDaLinha) {
  return (
    <button
      type="button"
      title={pasta.nome}
      onClick={(e) => {
        e.stopPropagation();
        aoAbrir(pasta.id);
      }}
      className="w-[clamp(150px,22vw,280px)] shrink-0 truncate text-left text-[13px] font-medium tracking-[0.01em] uppercase hover:underline"
    >
      {pasta.nome}
    </button>
  );
}

// a área (demanda) numa coluna fixa, alinhada de linha em linha como na lista densa (spec 098)
function Area({ pasta }: { pasta: PastaDaCarteira }) {
  const area = estiloDaPasta(pasta);
  const rotuloDaArea = useRotuloDaArea();
  const rotulo = rotuloDaArea(pasta.area);
  return (
    <span
      title={rotulo}
      className="hidden w-32 shrink-0 items-center gap-1.5 text-xs text-muted-foreground lg:flex"
    >
      <Icone nome={area.icone} classe={cn("size-3.5 shrink-0", area.texto)} />
      <span className="truncate">{rotulo}</span>
    </span>
  );
}

function Responsaveis({ pasta }: { pasta: PastaDaCarteira }) {
  const pessoas = [
    pasta.advogado && { ...pasta.advogado, papel: "Advogado" },
    pasta.estagiario && { ...pasta.estagiario, papel: "Estagiário" },
  ].filter((p) => p !== undefined);
  return (
    <span className="flex w-11 shrink-0 -space-x-1">
      {pessoas.length === 0 ? (
        <span
          title="Sem responsável definido"
          className="grid size-[22px] place-items-center rounded-full border border-dashed"
        >
          <Icone nome="pessoas" classe="size-2.5 text-muted-foreground" />
        </span>
      ) : (
        pessoas.map((p) => (
          <span
            key={`${p.papel}-${p.id}`}
            title={`${p.papel}: ${p.nome}`}
            className="rounded-full ring-2 ring-card"
          >
            <AvatarDaPessoa nome={p.nome} tamanho={22} decorativo />
          </span>
        ))
      )}
    </span>
  );
}

// etiquetas pequenas em linha: documentos do barema, próxima providência e CPF
function Etiquetas({ pasta }: { pasta: PastaDaCarteira }) {
  return (
    <span className="flex min-w-0 flex-1 items-center gap-1.5 overflow-hidden">
      <ChipDocumentos pasta={pasta} />
      <ProximaProvidencia pasta={pasta} />
      {pasta.cpfCnpj !== undefined && pasta.cpfCnpj !== "" && (
        <span className="hidden shrink-0 truncate rounded border px-1.5 text-[11px] leading-[18px] text-muted-foreground tabular-nums md:inline">
          {formatarDocumento(pasta.cpfCnpj)}
        </span>
      )}
    </span>
  );
}

function Contador({ n }: { n: number }) {
  return (
    <span
      title="Processos"
      className={cn(
        "grid size-5 shrink-0 place-items-center rounded-full border text-[10px] text-muted-foreground tabular-nums",
        n === 0 && "invisible",
      )}
    >
      {n}
    </span>
  );
}

// à direita, a data; no hover ou no foco, as ações aparecem no lugar dela sem pular a linha (spec 098)
function DataOuAcoes({
  pasta,
  aoAbrir,
  menu,
}: PropsDaLinha & { menu: ReactNode }) {
  return (
    <span className="relative flex w-28 shrink-0 items-center justify-end">
      <span className="hidden transition-opacity group-focus-within:opacity-0 group-hover:opacity-0 md:block">
        <QuandoMudou pasta={pasta} />
      </span>
      <span
        onClick={(e) => e.stopPropagation()}
        className="flex items-center gap-0.5 md:absolute md:inset-y-0 md:right-0 md:opacity-0 md:transition-opacity md:group-focus-within:opacity-100 md:group-hover:opacity-100"
      >
        <button
          type="button"
          aria-label={`Abrir a pasta de ${pasta.nome}`}
          title="Abrir pasta"
          onClick={() => aoAbrir(pasta.id)}
          className="grid size-7 place-items-center rounded-md text-muted-foreground hover:bg-card hover:text-foreground"
        >
          <Icone nome="pastaAberta" classe="size-4" />
        </button>
        {menu}
      </span>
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
      className="group relative flex h-[38px] cursor-pointer items-center gap-3 px-3 hover:bg-pairar"
    >
      <span
        aria-hidden="true"
        className={cn(
          "absolute inset-y-2 left-0 w-[2px] rounded-full opacity-70",
          area.trilho,
        )}
      />
      <TrocaDeStatus id={pasta.id} nome={pasta.nome} status={pasta.status} />
      <NomeQueAbre pasta={pasta} aoAbrir={aoAbrir} />
      <Area pasta={pasta} />
      <Responsaveis pasta={pasta} />
      <SinaisDaPasta pasta={pasta} />
      <Etiquetas pasta={pasta} />
      <Contador n={pasta.processos} />
      <DataOuAcoes pasta={pasta} aoAbrir={aoAbrir} menu={menu} />
    </li>
  );
}
