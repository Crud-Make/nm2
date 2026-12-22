import { Esqueleto } from "@/ui/estado";

import { useBaixarArquivoDoCalculo, type FormatoDoArquivo } from "../../api/arquivos-do-calculo";
import { useCalculosRecentes, useTiposDeCalculo, type CalculoResumo } from "../../api/planilha";
import { valorDoCalculo } from "../../formatacao";
import { TITULO_DE_SECAO } from "./visual";

type Props = { aoAbrir: (c: CalculoResumo) => void };

function quando(iso: string): string {
  return new Date(iso).toLocaleString("pt-BR", {
    timeZone: "America/Sao_Paulo",
    dateStyle: "short",
    timeStyle: "short",
  });
}

// o resumo do contrato traz o vínculo, não o número do processo nem o nome do cliente
function vinculoDo(c: CalculoResumo): string {
  if (c.processoId !== null) return "Ligado ao processo";
  if (c.clienteId !== null) return "Ligado ao cliente";
  return "Sem processo";
}

const COLUNAS =
  "grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-4 gap-y-0.5 lg:grid-cols-[minmax(0,1fr)_9rem_8.5rem_7.5rem_9.5rem]";

// os 10 últimos cálculos do escritório; abrir mostra o resultado gravado
export function CalculosRecentes({ aoAbrir }: Props) {
  const recentes = useCalculosRecentes();
  return (
    <section aria-labelledby="calculos-recentes" className="space-y-2">
      <h2 id="calculos-recentes" className={TITULO_DE_SECAO}>
        Cálculos recentes
      </h2>
      {recentes.isPending && (
        <div role="status" aria-label="Carregando os cálculos recentes" className="space-y-2">
          {[0, 1, 2].map((i) => (
            <Esqueleto key={i} className="h-10 w-full" />
          ))}
        </div>
      )}
      {recentes.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível carregar os cálculos recentes.{" "}
          <button type="button" className="underline" onClick={() => void recentes.refetch()}>
            Tentar de novo
          </button>
        </p>
      )}
      {recentes.data?.length === 0 && (
        <p className="border-y py-3 text-sm text-muted-foreground">Nenhum cálculo feito ainda.</p>
      )}
      {recentes.data !== undefined && recentes.data.length > 0 && (
        <Lista itens={recentes.data} aoAbrir={aoAbrir} />
      )}
    </section>
  );
}

function Lista({ itens, aoAbrir }: { itens: CalculoResumo[]; aoAbrir: Props["aoAbrir"] }) {
  const catalogo = useTiposDeCalculo();
  const baixar = useBaixarArquivoDoCalculo();
  const nomeDo = (tipo: string) => catalogo.data?.itens.find((t) => t.tipo === tipo)?.nome ?? "";
  return (
    <>
      <div
        aria-hidden
        className={`${COLUNAS} hidden px-2 text-[11px] font-medium text-muted-foreground lg:grid`}
      >
        <span>Cálculo</span>
        <span>Processo</span>
        <span className="text-right">Total</span>
        <span>Data</span>
        <span>Baixar</span>
      </div>
      <ul className="divide-y border-y">
        {itens.map((c) => (
          <ItemRecente
            key={c.id}
            calculo={c}
            tipo={nomeDo(c.tipo)}
            aoAbrir={aoAbrir}
            baixar={(formato) => baixar.mutate({ id: c.id, formato })}
            gerando={
              baixar.isPending && baixar.variables.id === c.id ? baixar.variables.formato : null
            }
          />
        ))}
      </ul>
      {baixar.error !== null && (
        <p role="alert" className="text-xs text-destructive">
          {baixar.error.message}
        </p>
      )}
    </>
  );
}

type PropsDoItem = {
  calculo: CalculoResumo;
  tipo: string;
  aoAbrir: Props["aoAbrir"];
  baixar: (f: FormatoDoArquivo) => void;
  gerando: FormatoDoArquivo | null;
};

function ItemRecente({ calculo: c, tipo, aoAbrir, baixar, gerando }: PropsDoItem) {
  return (
    <li className={`${COLUNAS} px-2 py-2`}>
      <span className="min-w-0">
        <button
          type="button"
          onClick={() => aoAbrir(c)}
          className="block max-w-full truncate rounded-sm text-left text-sm font-medium hover:underline focus-visible:outline-2 focus-visible:outline-(--calc-acento)"
        >
          {c.titulo}
        </button>
        <span className="block truncate text-[11px] text-muted-foreground">
          {[tipo, c.origem === "caco" ? "pelo Caco" : ""].filter(Boolean).join(" · ")}
        </span>
      </span>
      <span className="order-last col-span-2 text-xs text-texto-2 lg:order-none lg:col-span-1">
        {vinculoDo(c)}
        <span className="text-muted-foreground tabular-nums lg:hidden">
          {" "}
          · {quando(c.criadoEm)}
        </span>
      </span>
      <span className="text-right text-sm font-medium tabular-nums">
        {c.destaque != null ? valorDoCalculo(c.destaque.valor, c.destaque.tipo) : "—"}
      </span>
      <span className="hidden text-xs text-muted-foreground tabular-nums lg:inline">
        {quando(c.criadoEm)}
      </span>
      <Downloads titulo={c.titulo} baixar={baixar} gerando={gerando} />
    </li>
  );
}

const FORMATOS: { formato: FormatoDoArquivo; rotulo: string }[] = [
  { formato: "pdf", rotulo: "PDF" },
  { formato: "docx", rotulo: "Word" },
  { formato: "xlsx", rotulo: "Excel" },
];

type PropsDosDownloads = Pick<PropsDoItem, "baixar" | "gerando"> & { titulo: string };

function Downloads({ titulo, baixar, gerando }: PropsDosDownloads) {
  return (
    <span className="order-last col-span-2 flex gap-1 lg:order-none lg:col-span-1">
      {FORMATOS.map(({ formato, rotulo }) => (
        <button
          key={formato}
          type="button"
          disabled={gerando !== null}
          onClick={() => baixar(formato)}
          aria-label={`Baixar ${rotulo} de ${titulo}`}
          className="rounded-sm px-1.5 py-0.5 text-xs text-(--calc-acento) hover:bg-pairar focus-visible:outline-2 focus-visible:outline-(--calc-acento) disabled:opacity-60"
        >
          {gerando === formato ? "Gerando..." : rotulo}
        </button>
      ))}
    </span>
  );
}
