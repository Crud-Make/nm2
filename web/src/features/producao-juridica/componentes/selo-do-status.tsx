import type { DocumentoProducao } from "../api/tipos";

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
