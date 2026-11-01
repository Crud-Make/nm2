import { Esqueleto } from "@/ui/estado";

import { useIndices } from "../api/calculos";
import { mesBr, NOME_DO_INDICE } from "../formatacao";

// até que mês cada série do Bacen está importada: a conta não passa daí
export function IndicesUsados() {
  const indices = useIndices();
  if (indices.isPending) {
    return (
      <div role="status" aria-label="Carregando os índices oficiais">
        <Esqueleto className="h-4 w-64" />
      </div>
    );
  }
  if (indices.isError) {
    return (
      <p className="text-[11px] text-destructive">
        Não foi possível ver até quando os índices estão importados.{" "}
        <button type="button" className="underline" onClick={() => void indices.refetch()}>
          Tentar de novo
        </button>
      </p>
    );
  }
  if (indices.data.length === 0) {
    return (
      <p className="text-[11px] text-atencao">
        Os índices ainda não foram importados. Tente de novo em alguns minutos.
      </p>
    );
  }
  return (
    <p className="text-[11px] text-muted-foreground tabular-nums">
      Índices importados até:{" "}
      {indices.data.map((s) => `${NOME_DO_INDICE[s.indice]} ${mesBr(s.ultimoMes)}`).join(" · ")}
    </p>
  );
}
