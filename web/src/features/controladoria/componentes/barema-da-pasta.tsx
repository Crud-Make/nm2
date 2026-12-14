import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useAtribuirBarema,
  useMarcarItem,
  useModelosBarema,
  type BaremaDaPasta,
  type ItemBarema,
  type ModeloBarema,
} from "../api/barema";
import { SELECAO } from "./filtros-da-carteira";
import { ItemDoBarema } from "./item-do-barema";

// "Barema Inteligente" do NM ONE (ClientePastaPage.tsx:403-436): itens agrupados por modelo
export function BaremaDaPastaCartao({
  pastaId,
  barema,
}: {
  pastaId: string;
  barema: BaremaDaPasta;
}) {
  const marcar = useMarcarItem(pastaId);
  const grupos = agrupar(barema.itens);
  return (
    <section
      aria-labelledby="titulo-barema"
      className="space-y-4 rounded-xl border bg-card p-4"
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="titulo-barema" className="text-sm font-semibold">
          Barema Inteligente
        </h2>
        <AdicionarBarema pastaId={pastaId} barema={barema} />
      </div>
      {grupos.length === 0 ? (
        <p className="py-2 text-sm text-muted-foreground">
          Sem checklist ainda.
        </p>
      ) : (
        grupos.map(([modelo, itens]) => (
          <div key={modelo} className="space-y-1.5">
            <p className="text-xs font-medium text-muted-foreground">
              {modelo}
            </p>
            {itens.map((item) => (
              <ItemDoBarema
                key={item.id}
                item={item}
                ocupado={marcar.isPending && marcar.variables.id === item.id}
                aoMarcar={(status) => marcar.mutate({ id: item.id, status })}
              />
            ))}
          </div>
        ))
      )}
      {marcar.isError && <FalhaAoMarcar />}
    </section>
  );
}

function FalhaAoMarcar() {
  return (
    <p role="alert" className="text-sm text-destructive">
      Não foi possível marcar o item. Tente de novo.
    </p>
  );
}

function agrupar(itens: ItemBarema[]): [string, ItemBarema[]][] {
  const grupos = new Map<string, ItemBarema[]>();
  for (const item of [...itens].sort((a, b) => a.ordem - b.ordem)) {
    grupos.set(item.modelo, [...(grupos.get(item.modelo) ?? []), item]);
  }
  return [...grupos];
}

// só os modelos que a pasta ainda não tem, sem o base (NM ONE ClientePastaPage.tsx:134)
function AdicionarBarema({
  pastaId,
  barema,
}: {
  pastaId: string;
  barema: BaremaDaPasta;
}) {
  const modelos = useModelosBarema();
  if (modelos.isPending) {
    return (
      <Carregando rotulo="Carregando modelos">
        <Esqueleto className="h-8 w-48" />
      </Carregando>
    );
  }
  if (modelos.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar os modelos."
        aoTentar={() => void modelos.refetch()}
      />
    );
  }
  const jaTem = new Set(barema.itens.map((i) => i.modelo));
  const disponiveis = modelos.data.filter((m) => !m.base && !jaTem.has(m.nome));
  if (disponiveis.length === 0) return null;
  return <EscolherModelo pastaId={pastaId} modelos={disponiveis} />;
}

function EscolherModelo({
  pastaId,
  modelos,
}: {
  pastaId: string;
  modelos: ModeloBarema[];
}) {
  const atribuir = useAtribuirBarema(pastaId);
  return (
    <div className="flex flex-col items-end gap-1">
      <select
        aria-label="Adicionar barema"
        value=""
        disabled={atribuir.isPending}
        onChange={(e) =>
          e.target.value !== "" && atribuir.mutate(e.target.value)
        }
        className={`${SELECAO} h-8 w-48`}
      >
        <option value="">+ Adicionar barema</option>
        {modelos.map((m) => (
          <option key={m.id} value={m.id}>
            {m.nome}
          </option>
        ))}
      </select>
      {atribuir.isError && (
        <p role="alert" className="text-xs text-destructive">
          Não foi possível adicionar o barema.
        </p>
      )}
    </div>
  );
}
