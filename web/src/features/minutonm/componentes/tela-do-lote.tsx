import { Button } from "@/ui/button";
import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useAprovarMolde, useLote, type Lote } from "../api/lotes";
import { LinhaDaMinuta } from "./linha-da-minuta";

const ESTADOS_DO_LOTE: Record<Lote["estado"], string> = {
  aguardando_molde: "Esperando você aprovar o molde",
  gerando: "Gerando as demais minutas",
  concluido: "Concluído",
};

interface Props {
  loteId: string;
  aoAbrir: (minutaId: string) => void;
  aoVoltar: () => void;
}

export function TelaDoLote({ loteId, aoAbrir, aoVoltar }: Props) {
  const consulta = useLote(loteId);
  return (
    <section aria-labelledby="titulo-do-lote" className="space-y-3">
      <Button variante="fantasma" className="h-8" onClick={aoVoltar}>
        Voltar às minutas
      </Button>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo o lote">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler o lote."
          aoTentar={() => void consulta.refetch()}
        />
      ) : (
        <ConteudoDoLote lote={consulta.data} aoAbrir={aoAbrir} />
      )}
    </section>
  );
}

// o molde vem primeiro; os demais só geram depois do aceite
function ConteudoDoLote({ lote, aoAbrir }: { lote: Lote; aoAbrir: (id: string) => void }) {
  const molde = lote.minutas.find((m) => m.id === lote.moldeMinutaId);
  const demais = lote.minutas.filter((m) => m.id !== lote.moldeMinutaId);
  return (
    <>
      <div>
        <h1 id="titulo-do-lote" className="text-lg font-semibold">
          Lote: {lote.titulo}
        </h1>
        <p className="text-sm text-muted-foreground">
          {ESTADOS_DO_LOTE[lote.estado]} · {lote.minutas.length} clientes
        </p>
      </div>
      <h2 className="text-base font-semibold">Molde</h2>
      <ul className="divide-y border-y">
        {molde !== undefined && <LinhaDaMinuta minuta={molde} mostrarCliente aoAbrir={aoAbrir} />}
      </ul>
      {lote.estado === "aguardando_molde" && (
        <AprovarMolde lote={lote} prontoMolde={molde?.estado === "pronta"} />
      )}
      <h2 className="text-base font-semibold">Demais clientes</h2>
      {demais.length === 0 ? (
        <p className="text-sm text-muted-foreground">
          As minutas dos demais clientes saem depois que o molde for aprovado.
        </p>
      ) : (
        <ul className="divide-y border-y">
          {demais.map((m) => (
            <LinhaDaMinuta key={m.id} minuta={m} mostrarCliente aoAbrir={aoAbrir} />
          ))}
        </ul>
      )}
    </>
  );
}

function AprovarMolde({ lote, prontoMolde }: { lote: Lote; prontoMolde: boolean }) {
  const aprovar = useAprovarMolde(lote.id);
  return (
    <div className="space-y-1">
      <Button disabled={!prontoMolde || aprovar.isPending} onClick={() => aprovar.mutate()}>
        {aprovar.isPending ? "Aprovando…" : "Aprovar molde e gerar os demais"}
      </Button>
      <p className="border-l-2 border-atencao pl-3 text-sm text-texto-2">
        Nomes de terceiros que estiverem no molde podem ir para as outras minutas. Tire-os antes de
        aprovar.
      </p>
      {!prontoMolde && (
        <p className="text-sm text-muted-foreground">
          Revise o molde quando ficar pronto; os demais seguem o conteúdo dele.
        </p>
      )}
      {aprovar.isError && (
        <p role="alert" className="text-sm text-destructive">
          Não foi possível aprovar o molde. Tente de novo.
        </p>
      )}
    </div>
  );
}
