import type { Minuta } from "../api/minutas";
import { ETAPAS_DA_GERACAO } from "../formatacao";

// gerando: a etapa atual; pronta: o estilo e as orientações que entraram (spec 019, itens 4, 5 e 12)
export function DetalheDaGeracao({ minuta }: { minuta: Minuta }) {
  if (minuta.estado === "gerando") {
    return minuta.etapa === undefined ? null : (
      <p className="mt-1 text-sm text-muted-foreground">{ETAPAS_DA_GERACAO[minuta.etapa]}…</p>
    );
  }
  if (minuta.estado !== "pronta") return null;
  const habilidades = minuta.habilidades ?? [];
  return (
    <p className="mt-1 text-sm text-muted-foreground">
      {minuta.estilo === "proprio" && "Estilo: seu"}
      {minuta.estilo === "neutro" && "Estilo neutro (envie 3 peças suas)"}
      {minuta.estilo !== undefined && habilidades.length > 0 && " · "}
      {habilidades.length > 0 && `Orientações: ${habilidades.map((h) => h.nome).join(", ")}`}
    </p>
  );
}
