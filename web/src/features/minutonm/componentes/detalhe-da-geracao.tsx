import type { Minuta } from "../api/minutas";
import { textoDaEtapa, textoDoEstilo } from "../formatacao";

// gerando: a etapa atual; pronta: o estilo e as orientações que entraram (spec 019, itens 4, 5 e 12)
export function DetalheDaGeracao({ minuta }: { minuta: Minuta }) {
  if (minuta.estado === "gerando") {
    const etapa = textoDaEtapa(minuta);
    return etapa === undefined ? null : (
      <p className="mt-1 text-sm text-muted-foreground">{etapa}…</p>
    );
  }
  if (minuta.estado !== "pronta") return null;
  const habilidades = minuta.habilidades ?? [];
  const estilo = textoDoEstilo(minuta);
  return (
    <p className="mt-1 text-sm text-muted-foreground">
      {estilo}
      {estilo !== undefined && habilidades.length > 0 && " · "}
      {habilidades.length > 0 && `Orientações: ${habilidades.map((h) => h.nome).join(", ")}`}
    </p>
  );
}
