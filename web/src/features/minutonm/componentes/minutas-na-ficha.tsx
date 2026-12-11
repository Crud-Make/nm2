import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMinutas, type Minuta } from "../api/minutas";
import { formatarDataHora } from "../formatacao";
import { EstadoDaMinuta } from "./estado-da-minuta";
import { MarcaSigilosa } from "./marca-sigilosa";
import { MarcaDoModo, VeioDe } from "./modo-da-minuta";

interface Props {
  contatoId: string;
  aoAbrir: (minutaId: string) => void;
  // abre o MinutoNM com o caso deste cliente (/minutonm?contato=)
  aoPedirNova: () => void;
}

// aba "MinutoNM" da ficha do cliente: as minutas dele; a sigilosa de outro advogado o servidor já tira
export function MinutasNaFicha({ contatoId, aoAbrir, aoPedirNova }: Props) {
  const consulta = useMinutas(contatoId);
  if (consulta.isPending) return <Lendo />;
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler as minutas deste cliente. Confira a conexão e tente de novo."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const minutas = consulta.data.pages.flatMap((p) => p.itens);
  if (minutas.length === 0) {
    return (
      <div className="flex flex-col items-center gap-2 pb-6">
        <EstadoVazio titulo="Nenhuma minuta para este cliente" />
        <NovaMinuta aoPedir={aoPedirNova} />
      </div>
    );
  }
  return (
    <div className="space-y-2">
      <div className="flex justify-end">
        <NovaMinuta aoPedir={aoPedirNova} />
      </div>
      <ul className="divide-y border-y">
        {minutas.map((m) => (
          <Linha key={m.id} minuta={m} aoAbrir={aoAbrir} />
        ))}
      </ul>
      {consulta.hasNextPage && (
        <MostrarMais
          lendo={consulta.isFetchingNextPage}
          aoPedir={() => void consulta.fetchNextPage()}
        />
      )}
    </div>
  );
}

function NovaMinuta({ aoPedir }: { aoPedir: () => void }) {
  return (
    <Button variante="contorno" className="h-8" onClick={aoPedir}>
      Nova minuta
    </Button>
  );
}

function Lendo() {
  return (
    <Carregando rotulo="Lendo as minutas do cliente">
      <div className="space-y-2 py-2">
        <Esqueleto className="h-10 w-full" />
        <Esqueleto className="h-10 w-full" />
      </div>
    </Carregando>
  );
}

function MostrarMais({
  lendo,
  aoPedir,
}: {
  lendo: boolean;
  aoPedir: () => void;
}) {
  return (
    <div className="text-center">
      <Button
        variante="fantasma"
        className="h-8"
        disabled={lendo}
        onClick={aoPedir}
      >
        {lendo ? "Lendo…" : "Mostrar mais minutas"}
      </Button>
    </div>
  );
}

function Linha({
  minuta,
  aoAbrir,
}: {
  minuta: Minuta;
  aoAbrir: (id: string) => void;
}) {
  return (
    <li className="grid gap-x-6 gap-y-1 py-2.5 md:grid-cols-[minmax(0,1fr)_10rem_9rem] md:items-center">
      <div className="min-w-0">
        <button
          type="button"
          className="truncate text-left text-sm font-medium hover:underline"
          onClick={() => aoAbrir(minuta.id)}
        >
          {minuta.titulo}
        </button>
        <MarcaDoModo minuta={minuta} />
        {minuta.sigilosa === true && <MarcaSigilosa />}
        {minuta.origemId !== undefined && <VeioDe origemId={minuta.origemId} />}
      </div>
      <EstadoDaMinuta estado={minuta.estado} />
      <p className="text-sm text-muted-foreground tabular-nums md:text-right">
        {formatarDataHora(minuta.criadaEm)}
      </p>
    </li>
  );
}
