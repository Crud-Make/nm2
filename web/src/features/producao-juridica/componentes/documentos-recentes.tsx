import { EstadoErro } from "@/ui/estado";

import { useDocumentosRecentes } from "../api/documentos";
import type { DocumentoProducao, TipoProducao } from "../api/tipos";
import { formatarData } from "./constantes";

interface Props {
  tipo: TipoProducao;
  aoAbrir: (id: string) => void;
}

// como no NM ONE: sem documentos, a seção não aparece
export function DocumentosRecentes({ tipo, aoAbrir }: Props) {
  const consulta = useDocumentosRecentes(tipo);
  if (consulta.isPending) return null;
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não foi possível ler os documentos recentes."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  if (consulta.data.length === 0) return null;
  return (
    <section className="space-y-2">
      <h3 className="text-xs font-medium text-muted-foreground">Documentos recentes</h3>
      <ul className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3">
        {consulta.data.map((d) => (
          <li key={d.id}>
            <ItemDoDocumento documento={d} aoAbrir={() => aoAbrir(d.id)} />
          </li>
        ))}
      </ul>
    </section>
  );
}

function ItemDoDocumento({
  documento: d,
  aoAbrir,
}: {
  documento: DocumentoProducao;
  aoAbrir: () => void;
}) {
  return (
    <button
      type="button"
      onClick={aoAbrir}
      className="w-full min-w-0 rounded-md border p-2.5 text-left hover:bg-pairar"
    >
      <span className="flex items-center justify-between gap-2">
        <span className="truncate text-xs font-medium">{d.nome}</span>
        <SeloDoStatus status={d.status} />
      </span>
      <span className="mt-0.5 block truncate text-[11px] text-muted-foreground">
        {d.cliente?.nome ?? "Sem cliente vinculado"}
        {d.processo && <span className="tabular-nums"> · {d.processo.numero}</span>} ·{" "}
        {formatarData(d.atualizadoEm)}
      </span>
    </button>
  );
}

export function SeloDoStatus({ status }: { status: DocumentoProducao["status"] }) {
  const finalizado = status !== "rascunho";
  const rotulo = { rascunho: "Rascunho", finalizado: "Finalizado", protocolada: "Protocolada" }[
    status
  ];
  return (
    <span
      className={`shrink-0 rounded border px-1.5 py-0.5 text-[10px] ${finalizado ? "border-primary bg-primary text-primary-foreground" : "text-texto-2"}`}
    >
      {rotulo}
    </span>
  );
}
