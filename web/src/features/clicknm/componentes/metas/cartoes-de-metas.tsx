import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useMetas, type FiltroDeMetas, type Meta } from "../../api/metas";
import { formatarDia } from "../../metas";
import { BarraDeProgresso, nomesDos } from "./partes";

interface Props {
  filtro: FiltroDeMetas;
  aoAbrir: (id: string) => void;
}

// as metas em cartões, pelo número; o filtro de arquivadas troca as ativas pelas arquivadas
export function CartoesDeMetas(p: Props) {
  const metas = useMetas(p.filtro);
  if (metas.isPending) {
    return (
      <Carregando rotulo="Carregando as metas">
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
          <Esqueleto className="h-28" />
          <Esqueleto className="h-28" />
        </div>
      </Carregando>
    );
  }
  if (metas.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível carregar as metas."
        aoTentar={() => void metas.refetch()}
      />
    );
  }
  if (metas.data.length === 0) {
    const titulo =
      p.filtro.arquivadas === true ? "Nenhuma meta arquivada aqui" : "Nenhuma meta aqui";
    return <EstadoVazio titulo={titulo} />;
  }
  return (
    <ul aria-label="Metas" className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
      {metas.data.map((meta) => (
        <CartaoDaMeta key={meta.id} meta={meta} aoAbrir={() => p.aoAbrir(meta.id)} />
      ))}
    </ul>
  );
}

function CartaoDaMeta({ meta, aoAbrir }: { meta: Meta; aoAbrir: () => void }) {
  return (
    <li>
      <button
        type="button"
        onClick={aoAbrir}
        aria-label={`Abrir meta ${meta.numero} ${meta.nome}`}
        className="flex w-full flex-col gap-2 rounded-lg border bg-card p-3 text-left text-[13px] hover:bg-pairar"
      >
        <span className="flex items-baseline gap-2">
          <span className="text-xs text-muted-foreground tabular-nums">#{meta.numero}</span>
          <span className="min-w-0 flex-1 truncate font-medium">{meta.nome}</span>
          {meta.privada && <span className="text-xs text-muted-foreground">Privada</span>}
        </span>
        <BarraDeProgresso
          progresso={meta.progresso}
          cor={meta.cor}
          rotulo={`Progresso de ${meta.nome}`}
        />
        <span className="flex justify-between gap-2 text-xs text-texto-2">
          <span className="min-w-0 truncate">{nomesDos(meta.donos)}</span>
          <span className="shrink-0 tabular-nums">
            {meta.prazo === undefined ? "Sem prazo" : `Prazo ${formatarDia(meta.prazo)}`}
          </span>
        </span>
      </button>
    </li>
  );
}
