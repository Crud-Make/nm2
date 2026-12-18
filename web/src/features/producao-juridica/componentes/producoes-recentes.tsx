import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useProducoes } from "../api/documentos";
import type { CategoriaProducao, DocumentoProducao } from "../api/tipos";
import { AcoesDoDocumento } from "./acoes-do-documento";
import { categoriaDe } from "./categorias";
import { formatarData } from "./constantes";
import { Icone } from "./icones";

interface Props {
  meus: boolean;
  aoAbrir: (id: string) => void;
}

const COLUNAS =
  "grid grid-cols-[minmax(0,1.6fr)_minmax(0,1.6fr)_110px_minmax(0,1.1fr)_84px] items-center gap-3";

// spec 090, item 6: documento, processo ou cliente, data, responsável e ações
export function ProducoesRecentes({ meus, aoAbrir }: Props) {
  const consulta = useProducoes("todas", meus);
  const docs = consulta.data?.pages.flatMap((p) => p.itens) ?? [];
  return (
    <section aria-labelledby="producoes-titulo" className="pj-superficie min-w-0 rounded-xl p-5">
      <div className="mb-4 flex items-center justify-between gap-2">
        <h2 id="producoes-titulo" className="flex items-center gap-3 text-lg font-semibold">
          <Icone nome="historico" classe="size-6" />
          Produções Recentes
        </h2>
        {consulta.hasNextPage && (
          <button
            type="button"
            disabled={consulta.isFetchingNextPage}
            onClick={() => void consulta.fetchNextPage()}
            className="flex items-center gap-1.5 text-[15px] font-medium text-[var(--pj-azul-vivo)] hover:underline"
          >
            {consulta.isFetchingNextPage ? "Carregando…" : "Ver todas"}
            <Icone nome="seta" classe="size-4" />
          </button>
        )}
      </div>
      <Corpo consulta={consulta} docs={docs} meus={meus} aoAbrir={aoAbrir} />
    </section>
  );
}

interface CorpoProps extends Props {
  consulta: ReturnType<typeof useProducoes>;
  docs: DocumentoProducao[];
}

function Corpo({ consulta, docs, meus, aoAbrir }: CorpoProps) {
  if (consulta.isPending) {
    return (
      <Carregando rotulo="Lendo as produções">
        <div className="space-y-2">
          <Esqueleto className="h-9" />
          <Esqueleto className="h-9" />
          <Esqueleto className="h-9" />
        </div>
      </Carregando>
    );
  }
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler as produções recentes."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (docs.length === 0) {
    return (
      <p className="py-6 text-center text-sm text-muted-foreground">
        {meus
          ? "Você ainda não produziu documentos."
          : "O escritório ainda não produziu documentos."}
      </p>
    );
  }
  return <Tabela docs={docs} aoAbrir={aoAbrir} />;
}

function Tabela({ docs, aoAbrir }: { docs: DocumentoProducao[]; aoAbrir: (id: string) => void }) {
  return (
    <div role="table" aria-label="Produções recentes" className="overflow-x-auto">
      <div
        role="row"
        className={`${COLUNAS} min-w-[640px] rounded-md bg-pairar px-3 py-2 text-sm text-texto-2`}
      >
        <span role="columnheader">Documento</span>
        <span role="columnheader">Processo</span>
        <span role="columnheader">Data</span>
        <span role="columnheader">Responsável</span>
        <span role="columnheader" className="text-center">
          Ações
        </span>
      </div>
      {docs.map((d) => (
        <Linha key={d.id} documento={d} aoAbrir={() => aoAbrir(d.id)} />
      ))}
    </div>
  );
}

// cor do ícone por categoria, como a imagem: azul, roxo e verde suaves
const COR: Record<CategoriaProducao, string> = {
  peticao: "bg-[#6d4bd8]/20 text-[#8f73ff]",
  contrato: "bg-[#2f6bff]/15 text-[#2f6bff]",
  documento: "bg-[#2f6bff]/15 text-[#2f6bff]",
  oficio: "bg-[#16a34a]/15 text-[#22c55e]",
  outro: "bg-[#6d4bd8]/20 text-[#8f73ff]",
};

function Linha({ documento: d, aoAbrir }: { documento: DocumentoProducao; aoAbrir: () => void }) {
  const categoria = d.categoria ?? (d.tipo === "peticao" ? "peticao" : "documento");
  return (
    <div
      role="row"
      className={`${COLUNAS} pj-linha min-w-[640px] border-b px-3 py-1 text-[15px] last:border-b-0`}
    >
      <span role="cell" className="flex min-w-0 items-center gap-3">
        <span className={`grid size-7 shrink-0 place-items-center rounded-md ${COR[categoria]}`}>
          <Icone nome={categoriaDe(categoria).icone} classe="size-4" />
        </span>
        <button type="button" onClick={aoAbrir} className="truncate text-left hover:underline">
          {d.nome}
        </button>
      </span>
      <span role="cell" className="truncate text-texto-2 tabular-nums">
        {d.processo?.numero ?? d.cliente?.nome ?? "-"}
      </span>
      <span role="cell" className="text-texto-2 tabular-nums">
        {formatarData(d.atualizadoEm)}
      </span>
      <span role="cell" className="truncate text-texto-2">
        {d.autor?.nome ?? "-"}
      </span>
      <span role="cell">
        <AcoesDoDocumento documento={d} aoAbrir={aoAbrir} />
      </span>
    </div>
  );
}
