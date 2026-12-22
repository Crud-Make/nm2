import { Esqueleto } from "@/ui/estado";

import { useBaixarArquivoDoCalculo, type FormatoDoArquivo } from "../../api/arquivos-do-calculo";
import { useCalculosRecentes, useTiposDeCalculo, type CalculoResumo } from "../../api/planilha";
import { valorDoCalculo } from "../../formatacao";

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

// cada cálculo em duas linhas: título e total; tipo, vínculo, data e os arquivos
const COLUNAS = "grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-4 gap-y-1";

// os 10 últimos cálculos do escritório (no painel do histórico); abrir mostra o resultado gravado
export function CalculosRecentes({ aoAbrir }: Props) {
  const recentes = useCalculosRecentes();
  return (
    <section aria-labelledby="calculos-recentes" className="space-y-3">
      <div>
        <h2 id="calculos-recentes" className="text-base font-semibold text-foreground">
          Histórico de cálculos
        </h2>
        <p className="text-xs text-muted-foreground">Os 10 últimos cálculos do escritório.</p>
      </div>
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
    <li className={`${COLUNAS} px-1 py-2.5`}>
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
      <span className="text-right text-sm font-semibold text-(--calc-total) tabular-nums">
        {c.destaque != null ? valorDoCalculo(c.destaque.valor, c.destaque.tipo) : "—"}
      </span>
      <span className="text-[11px] text-texto-2 tabular-nums">
        {vinculoDo(c)} · {quando(c.criadoEm)}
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
    <span className="-mr-1.5 flex justify-end gap-0.5">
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
