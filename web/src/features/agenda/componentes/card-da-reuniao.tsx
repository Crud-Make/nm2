import { Esqueleto } from "@/ui/estado";

import { useReuniaoAtual } from "../api/reunioes";
import { dataDaReuniao } from "../formatacao";

const FAIXA = "flex h-10 shrink-0 items-center gap-2 border-b bg-card px-3 text-sm md:px-5";

// faixa logo abaixo do cabeçalho da conversa; sem reunião não ocupa espaço
export function CardDaReuniao({ conversaId }: { conversaId: string }) {
  const consulta = useReuniaoAtual(conversaId);
  if (consulta.isPending) {
    return (
      <div role="status" aria-label="Lendo a reunião" className={FAIXA}>
        <Esqueleto className="h-3.5 w-56" />
      </div>
    );
  }
  if (consulta.isError) {
    return (
      <div role="alert" className={FAIXA}>
        <span className="text-muted-foreground">Não foi possível ler a reunião.</span>
        <button
          type="button"
          onClick={() => void consulta.refetch()}
          className="font-medium underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          Tentar de novo
        </button>
      </div>
    );
  }
  return <Faixa reuniao={consulta.data} />;
}

type Reuniao = NonNullable<ReturnType<typeof useReuniaoAtual>["data"]>;

function Faixa({ reuniao }: { reuniao: Reuniao | null | undefined }) {
  if (reuniao === null || reuniao === undefined) return null;
  const quando = <span className="tabular-nums">{dataDaReuniao(reuniao.inicio)}</span>;
  if (reuniao.status === "desmarcada") {
    return (
      <p className={`${FAIXA} text-muted-foreground`}>
        Reunião desmarcada: <s>{quando}</s>
      </p>
    );
  }
  return (
    <div className={FAIXA}>
      <p className="min-w-0 flex-1 truncate">
        <span className="font-medium">Reunião marcada:</span> {quando}
      </p>
      {reuniao.link !== undefined && (
        <a
          href={reuniao.link}
          target="_blank"
          rel="noreferrer"
          className="shrink-0 font-medium text-canal-acento-texto underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        >
          Abrir no Google Agenda
        </a>
      )}
    </div>
  );
}
